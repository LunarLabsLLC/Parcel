package httpapi

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/apikeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/idempotency"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/publicpage"
	"github.com/LunarLabsLLC/Parcel/packages/contracts"
)

const (
	apiPrefix   = "/api/v1"
	claimedTime = time.Minute
)

type audience int

const (
	undeclared audience = iota
	everyone
	signedIn
	members
	administrators
)

type guard struct {
	audience      audience
	permissions   authz.Set
	sessionOnly   bool
	recent        time.Duration
	changesSignIn bool
	leaving       bool
	anyProject    bool
	teamLead      bool
}

var (
	public        = guard{audience: everyone}
	anyCaller     = guard{audience: signedIn}
	sessionUser   = guard{audience: signedIn, sessionOnly: true}
	recentUser    = guard{audience: signedIn, sessionOnly: true, recent: authz.RecentSignIn}
	instanceAdmin = guard{audience: administrators, sessionOnly: true, recent: authz.RecentSignIn}
)

func can(anyOf ...authz.Permission) guard {
	return guard{audience: members, permissions: anyOf}
}

func (a guard) withSession() guard {
	a.sessionOnly = true
	return a
}

func (a guard) withRecentSignIn() guard {
	a.sessionOnly, a.recent = true, authz.RecentSignIn
	return a
}

func (a guard) withFreshSignIn() guard {
	a.sessionOnly, a.recent = true, authz.FreshSignIn
	return a
}

func (a guard) toChangeSignIn() guard {
	a.changesSignIn = true
	return a
}

func (a guard) orLeaving() guard {
	a.leaving = true
	return a
}

func (a guard) orLead() guard {
	a.teamLead = true
	return a
}

func (a guard) inAnyProject() guard {
	a.anyProject = true
	return a
}

type option func(*route)

func throttled(r *route)         { r.throttled = true }
func idempotent(r *route)        { r.idempotent = true }
func returnsSecretOnce(r *route) { r.idempotent, r.withholdsSecret = true, true }

func replayedBy(current transport.Handler) option {
	return func(r *route) { r.idempotent, r.replay = true, current }
}

type route struct {
	method          string
	path            string
	access          guard
	throttled       bool
	idempotent      bool
	withholdsSecret bool
	replay          transport.Handler
}

func (s *Server) handle(pattern string, a guard, h transport.Handler, options ...option) {
	method, path, found := strings.Cut(pattern, " ")
	if !found || a.audience == undeclared || (a.audience == members && (len(a.permissions) == 0 || !strings.HasPrefix(path, "/orgs/{org}"))) ||
		(a.audience == administrators) != strings.HasPrefix(path, "/admin/") {
		panic("route " + pattern + " has no valid access policy")
	}
	r := route{method: method, path: path, access: a}
	for _, apply := range options {
		apply(&r)
	}
	if r.idempotent {
		h = s.withIdempotency(h, r)
	}
	s.routes = append(s.routes, r)
	s.mux.HandleFunc(method+" "+apiPrefix+path, func(w http.ResponseWriter, req *http.Request) {
		if err := s.serve(r, h, w, req); err != nil {
			s.fail(w, req, err)
		}
	})
}

func (s *Server) serve(r route, h transport.Handler, w http.ResponseWriter, req *http.Request) error {
	if r.throttled {
		if err := s.limitAddress(w, req); err != nil {
			return err
		}
	}
	if len(req.Header.Values("Authorization")) == 0 {
		if err := s.crossOrigin.Check(req); err != nil {
			return crossOriginRequest()
		}
		if site := req.Header.Get("Sec-Fetch-Site"); r.access.audience == administrators && (site == "cross-site" || site == "same-site") {
			return crossOriginRequest()
		}
	}
	rq := &transport.Request{Request: req, W: w}
	if r.access.audience == everyone {
		return h(rq)
	}
	principal, err := s.authenticate(req)
	if err != nil {
		return err
	}
	if r.access.sessionOnly && principal.APIKey != nil {
		return problem.Forbidden("session_required", "API keys cannot do this. Sign in instead.")
	}
	if r.access.audience == signedIn && principal.ServiceAccountID != "" {
		return problem.Forbidden("service_account_key", "This is about a person. A key of a service account only works on its organization.")
	}
	if r.access.audience == signedIn && principal.APIKey != nil && principal.APIKey.BucketID != "" {
		return problem.Forbidden("bucket_key", "This API key only works on one bucket.")
	}
	if r.access.audience == administrators && !principal.InstanceAdmin {
		return authz.InstanceAdminRequired()
	}
	rq.Principal = principal
	rq.Request = req.WithContext(authz.WithPrincipal(req.Context(), principal))
	if r.access.audience == members {
		target := authz.Target{
			Org: req.PathValue("org"), Project: req.PathValue("project"), Bucket: req.PathValue("bucket"),
			Leaving: r.access.leaving && principal.IsSessionOf(req.PathValue("user_id")), AnyProject: r.access.anyProject,
			TeamID: req.PathValue("team_id"), AsLead: r.access.teamLead,
		}
		if rq.Grant, err = s.Authorizer.Authorize(rq.Context(), principal, target, r.access.permissions...); err != nil {
			return err
		}
		rq.StillAllowed = func() error {
			principal, err := s.authenticate(req)
			if err == nil {
				_, err = s.Authorizer.Authorize(req.Context(), principal, target, r.access.permissions...)
			}
			return err
		}
	}
	limit := r.access.recent
	if r.access.changesSignIn {
		limit = principal.SignInChangeLimit()
	}
	if limit > 0 {
		if err := principal.NeedsSignInWithin(limit); err != nil {
			return err
		}
	}
	return h(rq)
}

func crossOriginRequest() error {
	return problem.Forbidden("cross_origin_request", "The browser sent this request from another site.")
}

func (s *Server) authenticate(r *http.Request) (authz.Principal, error) {
	if headers := r.Header.Values("Authorization"); len(headers) > 0 {
		scheme, credential, _ := strings.Cut(headers[0], " ")
		if len(headers) == 1 && strings.EqualFold(scheme, "Bearer") {
			p, err := s.APIKeys.Authenticate(r.Context(), credential)
			if err == nil || !errors.Is(err, apikeys.ErrInvalid) {
				return p, err
			}
		}
		return authz.Principal{}, problem.New(http.StatusUnauthorized, "invalid_api_key", "The API key is wrong, expired or revoked.")
	}
	return s.sessionPrincipal(r)
}

func (s *Server) withIdempotency(next transport.Handler, r route) transport.Handler {
	return func(rq *transport.Request) error {
		key := rq.Header.Get("Idempotency-Key")
		if key == "" {
			return next(rq)
		}
		body, err := io.ReadAll(http.MaxBytesReader(rq.W, rq.Body, transport.MaxJSONBytes))
		if err != nil {
			return problem.New(http.StatusRequestEntityTooLarge, "body_too_large", "The JSON body is too large.")
		}
		rq.Body = io.NopCloser(bytes.NewReader(body))
		claim, stored, err := s.Idempotency.Begin(rq.Context(), rq.Principal.ID(), key, rq.Method, rq.URL.RequestURI(), body)
		if err != nil {
			return err
		}
		if stored != nil {
			rq.W.Header().Set("Idempotency-Replayed", "true")
			if r.replay != nil {
				return r.replay(rq)
			}
			rq.W.Header().Set("Content-Type", "application/json")
			rq.W.Header().Set("Cache-Control", "no-store")
			rq.W.WriteHeader(stored.Status)
			_, err := rq.W.Write(stored.Body)
			return err
		}
		return s.runClaimed(rq, next, claim, r)
	}
}

func (s *Server) register() {
	s.handle("GET /openapi.yaml", public, func(rq *transport.Request) error {
		rq.W.Header().Set("Content-Type", "application/yaml")
		_, err := rq.W.Write(contracts.OpenAPI)
		return err
	})

	s.handle("GET /auth/config", public, s.authConfig)
	s.handle("POST /auth/register", public, s.registerAccount, throttled)
	s.handle("POST /auth/login", public, s.login)
	s.handle("POST /auth/logout", sessionUser, s.logout)
	s.handle("POST /auth/invitations/preview", public, s.previewInvitation, throttled)
	s.handle("POST /auth/invitations/accept", sessionUser, s.acceptInvitation, throttled)
	s.handle("POST /auth/recovery-links/check", public, s.checkRecoveryLink, throttled)
	s.handle("POST /auth/recovery-links/use", public, s.useRecoveryLink, throttled)

	const provider = "/auth/providers/{provider_id}"
	s.handle("POST "+provider+"/start", public, s.startSignIn, throttled)
	s.handle("GET "+provider+"/callback", public, s.returnFromProvider)
	s.handle("GET /auth/attempt", public, s.getSignInAttempt)
	s.handle("DELETE /auth/attempt", public, s.dropSignInAttempt)
	s.handle("POST /auth/attempt/connect", public, s.connectWithPassword)
	s.handle("POST /auth/attempt/register", public, s.registerWithProvider, throttled)
	s.handle("POST /auth/attempt/code", public, s.limitAttempt(s.finishSignInWithCode))
	s.handle("POST /auth/attempt/passkey", public, s.limitAttempt(s.finishSignInWithPasskey))
	s.handle("POST /auth/attempt/passkey/challenge", public, s.limitAttempt(s.startSecondStepWithPasskey))
	s.handle("POST /auth/passkey/challenge", public, s.startPasskeySignIn, throttled)

	s.handle("GET /me", anyCaller, s.getMe)
	s.handle("PATCH /me", sessionUser, s.updateMe)
	s.handle("POST /me/password", sessionUser, s.changePassword, throttled)
	s.handle("GET /me/sessions", sessionUser, s.listSessions)
	s.handle("DELETE /me/sessions", sessionUser, s.endOtherSessions)
	s.handle("DELETE /me/sessions/{session_id}", sessionUser, s.revokeSession)

	s.handle("GET /me/providers", sessionUser, s.listMyProviders)
	s.handle("POST /me/providers/{provider_id}/connect", recentUser.toChangeSignIn(), s.connectProvider, throttled)
	s.handle("DELETE /me/providers/{provider_id}", recentUser.toChangeSignIn(), s.disconnectProvider)

	s.handle("GET /me/two-step", sessionUser, s.getMyTwoStep)
	s.handle("POST /me/two-step/notices/seen", sessionUser, s.seeTwoStepNotices)
	s.handle("POST /me/two-step/authenticator-app", recentUser.toChangeSignIn(), s.startAuthenticatorApp, throttled)
	s.handle("POST /me/two-step/authenticator-app/confirm", recentUser, s.confirmAuthenticatorApp, throttled)
	s.handle("DELETE /me/two-step/authenticator-app", recentUser.toChangeSignIn(), s.removeAuthenticatorApp)
	s.handle("POST /me/two-step/recovery-codes", recentUser.toChangeSignIn(), s.replaceRecoveryCodes, throttled)
	s.handle("POST /me/passkeys/challenge", recentUser.toChangeSignIn(), s.startPasskey, throttled)
	s.handle("POST /me/passkeys", recentUser, s.addPasskey, throttled)
	s.handle("PATCH /me/passkeys/{passkey_id}", sessionUser, s.renamePasskey)
	s.handle("DELETE /me/passkeys/{passkey_id}", recentUser.toChangeSignIn(), s.removePasskey)

	s.handle("GET /orgs", anyCaller, s.listOrganizations)
	s.handle("POST /orgs", sessionUser, s.createOrganization, idempotent)

	const org = "/orgs/{org}"
	s.handle("GET "+org, can(authz.OrgRead), s.getOrganization)
	s.handle("GET "+org+"/usage", can(authz.BucketRead), s.getOrganizationUsage)
	s.handle("PATCH "+org+"/quota", can(authz.QuotaManage).withSession(), s.setOwnQuota)
	s.handle("GET "+org+"/running-uploads", can(authz.QuotaManage).withSession(), s.listRunningUploads)
	s.handle("POST "+org+"/running-uploads/end", can(authz.QuotaManage).withSession(), s.endRunningUploads)
	s.handle("PATCH "+org, can(authz.OrgUpdate), s.updateOrganization)
	s.handle("DELETE "+org, can(authz.OrgDelete), s.deleteOrganization)
	s.handle("GET "+org+"/two-step", can(authz.OrgRead), s.getTwoStepRequirement)
	s.handle("PUT "+org+"/two-step", can(authz.OrgSecurityManage).withRecentSignIn(), s.setTwoStepRequirement)
	s.handle("GET "+org+"/roles", can(authz.MemberRead), s.listRoles)
	s.handle("POST "+org+"/roles", can(authz.RoleManage), s.createRole, idempotent)
	s.handle("PATCH "+org+"/roles/{role_id}", can(authz.RoleManage), s.updateRole)
	s.handle("DELETE "+org+"/roles/{role_id}", can(authz.RoleManage), s.deleteRole)
	s.handle("GET "+org+"/members", can(authz.MemberRead), s.listMembers)
	s.handle("PATCH "+org+"/members/{user_id}", can(authz.MemberManage), s.updateMember)
	s.handle("GET "+org+"/members/{user_id}/access", can(authz.MemberRead), s.getMemberAccess)
	s.handle("DELETE "+org+"/members/{user_id}", can(authz.OrgRead).orLeaving(), s.removeMember)
	s.handle("GET "+org+"/invitations", can(authz.MemberManage), s.listInvitations)
	s.handle("POST "+org+"/invitations", can(authz.MemberManage).withSession(), s.createInvitation, returnsSecretOnce)
	s.handle("DELETE "+org+"/invitations/{invitation_id}", can(authz.MemberManage), s.revokeInvitation)
	s.handle("GET "+org+"/api-keys", can(authz.APIKeyRead), s.listAPIKeys)
	s.handle("POST "+org+"/api-keys", can(authz.APIKeyCreate).withSession(), s.createAPIKey, returnsSecretOnce)
	s.handle("PATCH "+org+"/api-keys/{api_key_id}", can(authz.APIKeyRead).withSession(), s.updateAPIKey)
	s.handle("DELETE "+org+"/api-keys/{api_key_id}", can(authz.APIKeyRead).withSession(), s.revokeAPIKey)
	s.handle("POST "+org+"/api-keys/{api_key_id}/rotate", can(authz.APIKeyCreate).withSession(), s.rotateAPIKey, returnsSecretOnce)
	s.handle("GET "+org+"/s3-keys", can(authz.APIKeyRead), s.listS3Keys)
	s.handle("POST "+org+"/s3-keys", can(authz.APIKeyCreate).withSession(), s.createS3Key, returnsSecretOnce)
	s.handle("DELETE "+org+"/s3-keys/{s3_key_id}", can(authz.APIKeyRead).withSession(), s.revokeS3Key)

	const team = org + "/teams/{team_id}"
	s.handle("GET "+org+"/teams", can(authz.MemberRead).orLead(), s.listTeams)
	s.handle("POST "+org+"/teams", can(authz.TeamManage), s.createTeam, idempotent)
	s.handle("GET "+team, can(authz.MemberRead).orLead(), s.getTeam)
	s.handle("PATCH "+team, can(authz.TeamManage).orLead(), s.updateTeam)
	s.handle("DELETE "+team, can(authz.TeamManage), s.deleteTeam)
	s.handle("GET "+team+"/members", can(authz.MemberRead).orLead(), s.listTeamMembers)
	s.handle("PUT "+team+"/members/{user_id}", can(authz.TeamManage).orLead(), s.addTeamMember)
	s.handle("PATCH "+team+"/members/{user_id}", can(authz.TeamManage).orLead(), s.setTeamLead)
	s.handle("DELETE "+team+"/members/{user_id}", can(authz.TeamManage).orLead(), s.removeTeamMember)
	s.handle("GET "+team+"/projects", can(authz.TeamManage).orLead(), s.listTeamProjects)

	const serviceAccount = org + "/service-accounts/{service_account_id}"
	manageServiceAccounts := can(authz.ServiceAccountManage).withSession()
	s.handle("GET "+org+"/service-account-settings", can(authz.MemberRead), s.getServiceAccountSettings)
	s.handle("PUT "+org+"/service-account-settings", can(authz.OrgSecurityManage).withRecentSignIn(), s.setServiceAccountSettings)
	s.handle("GET "+org+"/key-notices", manageServiceAccounts, s.listKeyNotices)
	s.handle("POST "+org+"/key-notices/seen", manageServiceAccounts, s.seeKeyNotices)
	s.handle("GET "+org+"/service-accounts", can(authz.MemberRead), s.listServiceAccounts)
	s.handle("POST "+org+"/service-accounts", manageServiceAccounts, s.createServiceAccount, idempotent)
	s.handle("GET "+serviceAccount, can(authz.MemberRead), s.getServiceAccount)
	s.handle("PATCH "+serviceAccount, manageServiceAccounts, s.updateServiceAccount)
	s.handle("DELETE "+serviceAccount, manageServiceAccounts, s.deleteServiceAccount)
	s.handle("POST "+serviceAccount+"/disable", manageServiceAccounts, s.disableServiceAccount)
	s.handle("POST "+serviceAccount+"/enable", manageServiceAccounts, s.enableServiceAccount)
	s.handle("GET "+serviceAccount+"/projects", manageServiceAccounts, s.listServiceAccountProjects)
	s.handle("GET "+serviceAccount+"/keys", can(authz.APIKeyRead), s.listServiceAccountKeys)
	s.handle("POST "+serviceAccount+"/keys", manageServiceAccounts, s.createServiceAccountKey, returnsSecretOnce)
	s.handle("POST "+serviceAccount+"/keys/{api_key_id}/rotate", manageServiceAccounts, s.rotateServiceAccountKey, returnsSecretOnce)
	s.handle("DELETE "+serviceAccount+"/keys/{api_key_id}", can(authz.ServiceAccountManage, authz.APIKeyRevoke).withSession(), s.revokeServiceAccountKey)
	s.handle("GET "+serviceAccount+"/s3-keys", can(authz.APIKeyRead), s.listServiceAccountS3Keys)
	s.handle("POST "+serviceAccount+"/s3-keys", manageServiceAccounts, s.createServiceAccountS3Key, returnsSecretOnce)
	s.handle("POST "+serviceAccount+"/s3-keys/{s3_key_id}/rotate", manageServiceAccounts, s.rotateServiceAccountS3Key, returnsSecretOnce)
	s.handle("DELETE "+serviceAccount+"/s3-keys/{s3_key_id}", can(authz.ServiceAccountManage, authz.APIKeyRevoke).withSession(), s.revokeServiceAccountS3Key)

	s.handle("GET "+org+"/audit-events", can(authz.AuditRead), s.listAuditEvents)
	s.handle("GET "+org+"/projects", can(authz.ProjectRead).inAnyProject(), s.listProjects)
	s.handle("POST "+org+"/projects", can(authz.ProjectCreate), s.createProject, idempotent)

	s.handle("GET "+org+"/share-settings", can(authz.SharesSettingsManage).withSession(), s.getShareSettings)
	s.handle("PATCH "+org+"/share-settings", can(authz.SharesSettingsManage).withSession(), s.updateShareSettings)

	const project = org + "/projects/{project}"
	s.handle("GET "+project, can(authz.ProjectRead), s.getProject)
	s.handle("PATCH "+project, can(authz.ProjectUpdate), s.updateProject)
	s.handle("DELETE "+project, can(authz.ProjectDelete), s.deleteProject)
	s.handle("GET "+project+"/usage", can(authz.BucketRead), s.getProjectUsage)
	s.handle("PATCH "+project+"/quota", can(authz.QuotaManage).withSession(), s.setProjectQuota)
	s.handle("GET "+project+"/access", can(authz.MemberRead, authz.ProjectGrant), s.listProjectAccess)
	s.handle("POST "+project+"/access", can(authz.ProjectGrant), s.giveProjectAccess, idempotent)
	s.handle("PATCH "+project+"/access/{access_id}", can(authz.ProjectGrant), s.changeProjectAccess)
	s.handle("DELETE "+project+"/access/{access_id}", can(authz.ProjectGrant), s.endProjectAccess)
	s.handle("GET "+project+"/buckets", can(authz.BucketRead), s.listBuckets)
	s.handle("POST "+project+"/buckets", can(authz.BucketCreate), s.createBucket, idempotent)
	s.handle("POST "+project+"/attached-buckets", can(authz.BucketCreate), s.attachBucket, idempotent)
	s.handle("POST "+project+"/attached-buckets/test", can(authz.BucketCreate), s.testAttachment)
	s.handle("GET "+project+"/restricted-objects", can(authz.ObjectRead), s.listRestrictedObjects)
	s.handle("GET "+project+"/share-settings", can(authz.SharesCreate, authz.SharesSettingsManage), s.getShareSettings)
	s.handle("PATCH "+project+"/share-settings", can(authz.SharesSettingsManage).withSession(), s.updateShareSettings)
	s.handle("GET "+project+"/shares", can(authz.SharesReadOwn, authz.SharesReadAll), s.listShares)
	s.handle("POST "+project+"/shares", can(authz.SharesCreate), s.createShare)
	s.handle("GET "+project+"/shares/{share_id}", can(authz.SharesReadOwn, authz.SharesReadAll), s.getShare)
	s.handle("PATCH "+project+"/shares/{share_id}", can(authz.SharesUpdateOwn, authz.SharesUpdateAll), s.updateShare)
	s.handle("DELETE "+project+"/shares/{share_id}", can(authz.SharesRevokeOwn, authz.SharesRevokeAll), s.revokeShare)
	s.handle("POST "+project+"/shares/{share_id}/restore", can(authz.SharesUpdateOwn, authz.SharesUpdateAll), s.restoreShare)

	const bucket = project + "/buckets/{bucket}"
	s.handle("GET "+bucket, can(authz.BucketRead), s.getBucket)
	s.handle("GET "+bucket+"/dependents", can(authz.BucketDelete), s.getBucketDependents)
	s.handle("PATCH "+bucket, can(authz.BucketUpdate), s.updateBucket)
	s.handle("DELETE "+bucket, can(authz.BucketDelete), s.deleteBucket)
	s.handle("PATCH "+bucket+"/attachment", can(authz.BucketUpdate), s.reconnectBucket)
	s.handle("POST "+bucket+"/attachment/sync", can(authz.BucketUpdate), s.syncBucket)
	s.handle("GET "+bucket+"/share-settings", can(authz.SharesCreate, authz.SharesSettingsManage), s.getShareSettings)
	s.handle("PATCH "+bucket+"/share-settings", can(authz.SharesSettingsManage).withSession(), s.updateShareSettings)
	s.handle("GET "+bucket+"/objects", can(authz.ObjectRead), s.listObjects)
	s.handle("DELETE "+bucket+"/objects", can(authz.ObjectDelete), s.deleteObject)
	s.handle("GET "+bucket+"/objects/metadata", can(authz.ObjectRead), s.getObjectMetadata)
	s.handle("PATCH "+bucket+"/objects/metadata", can(authz.ObjectWrite), s.updateObjectMetadata)
	s.handle("GET "+bucket+"/objects/content", can(authz.ObjectRead), s.downloadObject)
	s.handle("PUT "+bucket+"/objects/content", can(authz.ObjectWrite), s.uploadObject)
	s.handle("POST "+bucket+"/presign", can(authz.ObjectRead, authz.ObjectWrite), s.presignObject)
	s.handle("POST "+bucket+"/previews", can(authz.ObjectRead).withSession(), s.previewObjects)

	s.handle("POST "+bucket+"/shares", can(authz.SharesCreate), s.uploadShare)
	s.handle("POST "+bucket+"/sharex-config", can(authz.APIKeyCreate).withSession(), s.createShareXConfig, returnsSecretOnce)

	const uploads = bucket + "/multipart-uploads"
	s.handle("GET "+uploads, can(authz.ObjectWrite), s.listMultipartUploads)
	s.handle("POST "+uploads, can(authz.ObjectWrite), s.createMultipartUpload, idempotent)
	s.handle("GET "+uploads+"/{upload_id}", can(authz.ObjectWrite), s.getMultipartUpload)
	s.handle("DELETE "+uploads+"/{upload_id}", can(authz.ObjectWrite), s.abortMultipartUpload)
	s.handle("PUT "+uploads+"/{upload_id}/parts/{part_number}", can(authz.ObjectWrite), s.uploadPart)
	s.handle("POST "+uploads+"/{upload_id}/complete", can(authz.ObjectWrite), s.completeMultipartUpload)

	s.handle("POST /abuse-reports", public, s.reportAbuse)

	const identityProviders = "/admin/authentication/providers"
	s.handle("GET /admin/authentication", instanceAdmin, s.getAuthentication)
	s.handle("POST "+identityProviders, instanceAdmin.withFreshSignIn(), s.createIdentityProvider)
	s.handle("POST "+identityProviders+"/test", instanceAdmin, s.testIdentityProvider)
	s.handle("GET "+identityProviders+"/{provider_id}", instanceAdmin, s.getIdentityProvider)
	s.handle("PATCH "+identityProviders+"/{provider_id}", instanceAdmin.withFreshSignIn(), s.updateIdentityProvider)
	s.handle("DELETE "+identityProviders+"/{provider_id}", instanceAdmin.withFreshSignIn(), s.deleteIdentityProvider)
	s.handle("POST "+identityProviders+"/{provider_id}/test", instanceAdmin, s.testSavedIdentityProvider)

	s.handle("GET /admin/accounts", instanceAdmin, s.findAccounts)
	s.handle("DELETE /admin/accounts/{account_id}/sessions", instanceAdmin, s.endAccountSessions)
	s.handle("DELETE /admin/accounts/{account_id}/two-step", instanceAdmin.withFreshSignIn(), s.resetTwoStep)
	s.handle("POST /admin/accounts/{account_id}/recovery-link", instanceAdmin.withFreshSignIn(), s.createRecoveryLink, throttled, returnsSecretOnce)
	s.handle("DELETE /admin/accounts/{account_id}/recovery-link", instanceAdmin, s.revokeRecoveryLink)
	s.handle("PUT /admin/accounts/{account_id}/organization-limit", instanceAdmin, s.setOrganizationLimit)
	s.handle("PUT /admin/accounts/{account_id}/instance-admin", instanceAdmin.withFreshSignIn(), s.setInstanceAdmin)

	s.handle("GET /admin/invitations", instanceAdmin, s.listInstanceInvitations)
	s.handle("POST /admin/invitations", instanceAdmin, s.createInstanceInvitation, returnsSecretOnce)
	s.handle("DELETE /admin/invitations/{invitation_id}", instanceAdmin, s.revokeInstanceInvitation)

	s.handle("GET /admin/audit-events", instanceAdmin, s.listInstanceAuditEvents)
	s.handle("GET /admin/audit-settings", instanceAdmin, s.getAuditSettings)
	s.handle("PUT /admin/audit-settings", instanceAdmin.withFreshSignIn(), s.setAuditSettings)

	const organizations = "/admin/organizations"
	s.handle("GET "+organizations, instanceAdmin, s.listOrganizationQuotas)
	s.handle("PUT "+organizations+"/{organization_id}/quota", instanceAdmin, s.setOrganizationQuota)
	s.handle("POST "+organizations+"/{organization_id}/recount", instanceAdmin, s.recountOrganization)
	s.handle("GET "+organizations+"/{organization_id}/running-uploads", instanceAdmin, s.countRunningUploads)
	s.handle("POST "+organizations+"/{organization_id}/running-uploads/end", instanceAdmin, s.endAllRunningUploads)

	const moderation = "/admin/moderation"
	s.handle("GET "+moderation+"/summary", instanceAdmin, s.moderationSummary)
	s.handle("GET "+moderation+"/cases", instanceAdmin, s.listModerationCases)
	s.handle("GET "+moderation+"/cases/{case_id}", instanceAdmin, s.getModerationCase)
	s.handle("POST "+moderation+"/cases/{case_id}/actions", instanceAdmin, s.actOnModerationCase, replayedBy(s.getModerationCase))
	s.handle("GET "+moderation+"/policy", instanceAdmin, s.getModerationPolicy)
	s.handle("PATCH "+moderation+"/policy", instanceAdmin, s.updateModerationPolicy, replayedBy(s.getModerationPolicy))
	s.handle("POST "+moderation+"/policy/dry-run", instanceAdmin, s.dryRunModerationPolicy)
	s.handle("GET "+moderation+"/scanners", instanceAdmin, s.listScanners)
	s.handle("GET "+moderation+"/suspensions", instanceAdmin, s.listSuspensions)
	s.handle("DELETE "+moderation+"/suspensions/{organization_id}", instanceAdmin, s.liftSuspension, idempotent)

	s.mux.HandleFunc("GET /report", s.reportPage)
	s.mux.HandleFunc("POST /report", s.reportPage)
	s.mux.HandleFunc(publicpage.AssetPattern, s.reportAsset)
	s.mux.HandleFunc("/", s.unmatched)
}

func (s *Server) unmatched(w http.ResponseWriter, r *http.Request) {
	if s.Web.Serve(w, r) {
		return
	}
	var allowed []string
	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		probe := &http.Request{Method: method, URL: r.URL, Host: r.Host}
		if _, pattern := s.mux.Handler(probe); pattern != "/" {
			allowed = append(allowed, method)
		}
	}
	if len(allowed) == 0 {
		s.fail(w, r, problem.New(http.StatusNotFound, "no_such_route", "This path does not exist."))
		return
	}
	w.Header().Set("Allow", strings.Join(allowed, ", "))
	s.fail(w, r, problem.New(http.StatusMethodNotAllowed, "method_not_allowed", "This path does not accept "+r.Method+"."))
}

func (s *Server) runClaimed(rq *transport.Request, next transport.Handler, claim *idempotency.Claim, r route) error {
	recorder := &transport.Recorder{ResponseWriter: rq.W, Capture: !r.withholdsSecret && r.replay == nil}
	rq.W = recorder
	if !r.withholdsSecret {
		detached, cancel := context.WithTimeout(context.WithoutCancel(rq.Context()), claimedTime)
		defer cancel()
		rq.Request = rq.WithContext(detached)
	}
	failure := next(rq)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(rq.Context()), 5*time.Second)
	defer cancel()
	settle := claim.Release
	if failure == nil {
		settle = func(ctx context.Context) error {
			return claim.Finish(ctx, idempotency.Response{Status: recorder.Status, Body: recorder.Body}, r.withholdsSecret)
		}
	}
	if err := settle(ctx); err != nil {
		s.log.ErrorContext(ctx, "could not settle idempotency key", "error", err)
	}
	return failure
}
