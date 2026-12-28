package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/apikeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/shares/settings"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
)

func (s *Server) listOrganizations(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.Tenancy.ListOrganizations(rq.Context(), rq.Principal, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) createOrganization(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}](rq)
	if err != nil {
		return err
	}
	org, err := s.Tenancy.CreateOrganization(rq.Context(), rq.Principal.UserID, in.Name, in.Slug)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, org)
}

func (s *Server) getOrganization(rq *transport.Request) error {
	org, err := s.Tenancy.GetOrganization(rq.Context(), rq.Grant.OrgID)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, org)
}

func (s *Server) updateOrganization(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name string `json:"name"`
	}](rq)
	if err != nil {
		return err
	}
	org, err := s.Tenancy.RenameOrganization(rq.Context(), rq.Grant.OrgID, in.Name)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, org)
}

func (s *Server) deleteOrganization(rq *transport.Request) error {
	if err := s.Tenancy.DeleteOrganization(rq.Context(), rq.Grant.OrgID); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) listRoles(rq *transport.Request) error {
	roles, err := s.Tenancy.ListRoles(rq.Context(), rq.Grant.OrgID)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, roles)
}

func (s *Server) getTwoStepRequirement(rq *transport.Request) error {
	requirement, err := s.Tenancy.TwoStepRequirement(rq.Context(), rq.Grant)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, requirement)
}

func (s *Server) setTwoStepRequirement(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Required *bool  `json:"required"`
		Review   string `json:"review"`
	}](rq)
	if err != nil {
		return err
	}
	if in.Required == nil {
		return problem.InvalidField("required", "must be true or false")
	}
	var requirement tenancy.TwoStepRequirement
	if *in.Required {
		requirement, err = s.Tenancy.RequireTwoStep(rq.Context(), rq.Grant, in.Review)
	} else {
		requirement, err = s.Tenancy.StopRequiringTwoStep(rq.Context(), rq.Grant)
	}
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, requirement)
}

func (s *Server) listMembers(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	var withoutTwoStep bool
	if asked := rq.URL.Query().Get("without_two_step"); asked != "" {
		if withoutTwoStep, err = strconv.ParseBool(asked); err != nil {
			return problem.InvalidField("without_two_step", "must be true or false")
		}
	}
	list, err := s.Tenancy.ListMembers(rq.Context(), rq.Grant, withoutTwoStep, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func pathID(rq *transport.Request, name, resource string) (string, error) {
	id := rq.PathValue(name)
	if !validate.UUID(id) {
		return "", problem.NotFound(resource)
	}
	return id, nil
}

func (s *Server) updateMember(rq *transport.Request) error {
	userID, err := pathID(rq, "user_id", "member")
	if err != nil {
		return err
	}
	in, err := transport.Decode[struct {
		RoleID string `json:"role_id"`
	}](rq)
	if err != nil {
		return err
	}
	if !validate.UUID(in.RoleID) {
		return problem.InvalidField("role_id", "must be a role ID")
	}
	member, err := s.Tenancy.SetMemberRole(rq.Context(), rq.Grant, userID, in.RoleID)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, member)
}

func (s *Server) removeMember(rq *transport.Request) error {
	userID, err := pathID(rq, "user_id", "member")
	if err != nil {
		return err
	}
	leaving := rq.Principal.APIKey == nil && userID == rq.Principal.UserID
	if err := s.Tenancy.RemoveMember(rq.Context(), rq.Grant, userID, leaving); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) listInvitations(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.Tenancy.ListInvitations(rq.Context(), rq.Grant.OrgID, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

type createdInvitation struct {
	Invitation tenancy.Invitation `json:"invitation"`
	Token      string             `json:"token"`
	URL        string             `json:"url"`
}

func (s *Server) createInvitation(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Email  string `json:"email"`
		RoleID string `json:"role_id"`
	}](rq)
	if err != nil {
		return err
	}
	invitation, token, err := s.Tenancy.Invite(rq.Context(), rq.Grant, rq.Principal.UserID, in.Email, in.RoleID)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, createdInvitation{Invitation: invitation, Token: token, URL: s.cfg.PublicURL.String() + "/invite#" + token})
}

func (s *Server) revokeInvitation(rq *transport.Request) error {
	id, err := pathID(rq, "invitation_id", "invitation")
	if err != nil {
		return err
	}
	if err := s.Tenancy.RevokeInvitation(rq.Context(), rq.Grant.OrgID, id); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) listAPIKeys(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.APIKeys.List(rq.Context(), rq.Grant.OrgID, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

type createdAPIKey struct {
	APIKey apikeys.Key `json:"api_key"`
	Token  string      `json:"token"`
}

func (s *Server) createAPIKey(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name      string                        `json:"name"`
		Scopes    authz.Set                     `json:"scopes"`
		ProjectID *string                       `json:"project_id"`
		BucketID  *string                       `json:"bucket_id"`
		ExpiresAt transport.Optional[time.Time] `json:"expires_at"`

		ShareLifetime *settings.Lifetime `json:"share_expires_in_seconds"`
	}](rq)
	if err != nil {
		return err
	}
	if !in.ExpiresAt.Set {
		return expiryRequired()
	}
	key, token, err := s.APIKeys.Create(rq.Context(), rq.Grant, rq.Principal.UserID,
		apikeys.NewKey{Name: in.Name, Scopes: in.Scopes, ProjectID: in.ProjectID, BucketID: in.BucketID, ExpiresAt: in.ExpiresAt.Value, ShareLifetime: in.ShareLifetime})
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, createdAPIKey{APIKey: key, Token: token})
}

func expiryRequired() error {
	return problem.InvalidField("expires_at", "is required; send null for a key that never expires")
}

func (s *Server) rotateAPIKey(rq *transport.Request) error {
	id, err := pathID(rq, "api_key_id", "API key")
	if err != nil {
		return err
	}
	in, err := transport.Decode[struct {
		GracePeriodSeconds int64 `json:"grace_period_seconds"`
	}](rq)
	if err != nil {
		return err
	}
	grace := time.Duration(min(max(in.GracePeriodSeconds, -1), 1<<31)) * time.Second
	key, token, err := s.APIKeys.Rotate(rq.Context(), rq.Grant.OrgID, rq.Principal.UserID, id, grace)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, createdAPIKey{APIKey: key, Token: token})
}

func (s *Server) updateAPIKey(rq *transport.Request) error {
	id, err := pathID(rq, "api_key_id", "API key")
	if err != nil {
		return err
	}
	in, err := transport.Decode[struct {
		ShareLifetime transport.Optional[settings.Lifetime] `json:"share_expires_in_seconds"`
	}](rq)
	if err != nil {
		return err
	}
	if !in.ShareLifetime.Set {
		return problem.InvalidField("share_expires_in_seconds", "is required; send null to follow the project")
	}
	key, err := s.APIKeys.SetShareLifetime(rq.Context(), rq.Grant, id, in.ShareLifetime.Value)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, key)
}

func (s *Server) revokeAPIKey(rq *transport.Request) error {
	id, err := pathID(rq, "api_key_id", "API key")
	if err != nil {
		return err
	}
	if err := s.APIKeys.Revoke(rq.Context(), rq.Grant, rq.Principal.UserID, id); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) listAuditEvents(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	q := rq.URL.Query()
	filter := audit.Filter{
		Action: q.Get("action"), ActorID: q.Get("actor_id"), ProjectID: q.Get("project_id"),
		ResourceType: q.Get("resource_type"), ResourceID: q.Get("resource_id"),
	}
	for name, id := range map[string]string{"actor_id": filter.ActorID, "project_id": filter.ProjectID, "resource_id": filter.ResourceID} {
		if id != "" && !validate.UUID(id) {
			return problem.InvalidField(name, "must be a UUID")
		}
	}
	for name, into := range map[string]**time.Time{"since": &filter.Since, "until": &filter.Until} {
		raw := q.Get(name)
		if raw == "" {
			continue
		}
		at, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return problem.InvalidField(name, "must be an RFC 3339 time such as 2026-01-31T12:00:00Z")
		}
		*into = &at
	}
	list, err := audit.List(rq.Context(), s.Pool, rq.Grant.OrgID, filter, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}
