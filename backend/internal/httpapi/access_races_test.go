package httpapi_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func (tn tenant) together(requests ...func() response) []response {
	in := tn.in
	in.t.Helper()
	release := in.holds(`organizations WHERE id = $1`, tn.org)
	answers := make([]response, len(requests))
	var running sync.WaitGroup
	for i, request := range requests {
		running.Go(func() { answers[i] = request() })
	}
	in.wantWaiting(len(requests))
	release()
	running.Wait()
	return answers
}

func statuses(answers []response) string {
	var out []string
	for _, r := range answers {
		if r.StatusCode < 400 {
			out = append(out, fmt.Sprint(r.StatusCode))
		} else {
			out = append(out, r.str("code"))
		}
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

func TestAChangeThatWaitsLosesToADemotion(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.furnished("olive")
	ada := owner.colleague("ada", "admin")
	viewer, reader := owner.role("viewer"), owner.customRole("Reader", authz.ProjectRead)
	ends := time.Now().Add(time.Hour)
	account, team, access := owner.within("/service-accounts/"+owner.accountID), owner.within("/teams/"+owner.teamID), owner.within("/projects/app/access")
	for _, r := range []struct {
		method, path string
		body         any
	}{
		{"POST", owner.within("/roles"), object{"name": "Late", "permissions": []string{"org:read"}}},
		{"PATCH", owner.within("/roles/" + reader), owner.edit(reader, object{"name": "Late"})},
		{"DELETE", owner.within("/roles/" + reader), nil},
		{"POST", owner.within("/teams"), object{"name": "Late"}},
		{"PATCH", team, object{"name": "Late"}},
		{"DELETE", team, nil},
		{"PUT", team + "/members/" + ada.userID, nil},
		{"PATCH", team + "/members/" + owner.member, object{"lead": true}},
		{"DELETE", team + "/members/" + owner.member, nil},
		{"POST", access, object{"holder": object{"type": "member", "id": owner.member}, "role_id": viewer}},
		{"PATCH", access + "/" + owner.accessID, object{"role_id": reader}},
		{"DELETE", access + "/" + owner.accessID, nil},
		{"POST", owner.within("/service-accounts"), object{"name": "Late", "role_id": viewer}},
		{"PATCH", account, object{"role_id": viewer}},
		{"POST", account + "/disable", nil},
		{"DELETE", account, nil},
		{"POST", account + "/keys", owner.serviceKeyBody(authz.Set{authz.ObjectRead}, nil)},
		{"POST", account + "/keys/" + owner.serviceID + "/rotate", object{"expires_at": ends}},
		{"POST", account + "/s3-keys", object{"name": "late", "scopes": []string{"object:read"}, "bucket_id": owner.bucket}},
		{"POST", account + "/s3-keys/" + owner.serviceS3ID + "/rotate", object{"grace_period_seconds": 0}},
		{"PATCH", owner.within("/members/" + owner.member), object{"role_id": viewer}},
		{"DELETE", owner.within("/members/" + owner.member), nil},
		{"POST", owner.within("/invitations"), object{"email": "late@example.test", "role_id": viewer}},
	} {
		in.exec(`UPDATE memberships SET role_id = $1 WHERE user_id = $2`, owner.role("admin"), ada.userID)
		untouched := in.fingerprint(owner.org)
		answer := in.changesWhile(func() response { return ada.send(r.method, r.path, r.body) }, "organizations", owner.org,
			`UPDATE memberships SET role_id = $1 WHERE user_id = $2`, viewer, ada.userID)
		if answer.StatusCode != 403 || answer.str("code") != "permission_denied" {
			t.Errorf("%s %s after the demotion = %d %s", r.method, r.path, answer.StatusCode, answer.body)
		}
		after := in.fingerprint(owner.org)
		delete(untouched, "memberships")
		delete(after, "memberships")
		if !maps.Equal(untouched, after) {
			t.Errorf("%s %s changed something after the demotion", r.method, r.path)
		}
	}
}

func TestAChangeThatWaitsLosesToADisabledAccount(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	account := owner.serviceAccount("ci", owner.role("admin"))
	robot := in.keyClient(second(owner.serviceKey(account, authz.Set{authz.OrgRead, authz.RoleManage}, nil)))
	answer := in.changesWhile(func() response {
		return robot.send("POST", owner.within("/roles"), object{"name": "Late", "permissions": []string{"org:read"}})
	}, "organizations", owner.org, `UPDATE service_accounts SET disabled_at = now() WHERE id = $1`, account)
	if answer.StatusCode != 404 || in.count(`SELECT count(*) FROM roles WHERE name = 'Late'`) != 0 {
		t.Errorf("a disabled account finished its change: %d %s", answer.StatusCode, answer.body)
	}
}

func TestAChangeThatWaitsUsesWhatIsLeftOfTheRole(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	ada, vera := owner.colleague("ada", "admin"), owner.join("vera", "viewer")
	auditor := owner.customRole("Auditor", authz.AuditRead)
	less := owner.customRole("Less", authz.RoleManage, authz.MemberManage, authz.MemberRead, authz.ServiceAccountManage, authz.ProjectGrant, authz.ProjectRead, authz.BucketRead, authz.ObjectRead)
	account := owner.serviceAccount("ci", owner.role("viewer"))
	for _, r := range []struct {
		method, path, code string
		body               any
	}{
		{"POST", owner.within("/roles"), "role_exceeds_your_own", object{"name": "Late", "permissions": []string{"org:read", "audit:read"}}},
		{"PATCH", owner.within("/members/" + vera.userID), "role_exceeds_your_own", object{"role_id": auditor}},
		{"DELETE", owner.within("/roles/" + auditor), "role_exceeds_your_own", nil},
		{"POST", owner.within("/service-accounts"), "role_exceeds_your_own", object{"name": "Late", "role_id": auditor}},
		{"POST", owner.within("/service-accounts/" + account + "/keys"), "validation_failed", owner.serviceKeyBody(authz.Set{authz.AuditRead}, nil)},
		{"POST", owner.within("/projects/app/access"), "role_exceeds_your_own", object{"holder": object{"type": "member", "id": vera.userID}, "role_id": owner.role("developer")}},
	} {
		in.exec(`UPDATE memberships SET role_id = $1 WHERE user_id = $2`, owner.role("admin"), ada.userID)
		answer := in.changesWhile(func() response { return ada.send(r.method, r.path, r.body) }, "organizations", owner.org,
			`UPDATE memberships SET role_id = $1 WHERE user_id = $2`, less, ada.userID)
		if answer.StatusCode < 400 || answer.str("code") != r.code {
			t.Errorf("%s %s with a smaller role = %d %s, want %s", r.method, r.path, answer.StatusCode, answer.body, r.code)
		}
	}
}

func TestARoleGrownMeanwhileCannotBeGiven(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	reader := owner.customRole("Reader", authz.ProjectRead)
	stella := owner.newcomer("stella", authz.MemberManage, authz.ProjectRead, authz.ServiceAccountManage, authz.ProjectGrant)
	vera := owner.newcomer("vera")
	team := owner.team("Design")
	for _, r := range []struct {
		method, path string
		body         any
	}{
		{"PATCH", owner.within("/members/" + vera.userID), object{"role_id": reader}},
		{"PATCH", owner.within("/members/" + stella.userID), object{"role_id": reader}},
		{"POST", owner.within("/service-accounts"), object{"name": "Late", "role_id": reader}},
		{"POST", owner.within("/projects/app/access"), object{"holder": object{"type": "team", "id": team}, "role_id": reader}},
	} {
		in.exec(`UPDATE roles SET permissions = '{org:read,project:read}' WHERE id = $1`, reader)
		in.changesWhile(func() response { return stella.send(r.method, r.path, r.body) }, "organizations", owner.org,
			`UPDATE roles SET permissions = '{org:read,project:read,project:delete}' WHERE id = $1`, reader).is(403, "role_exceeds_your_own")
	}
}

func TestLimitsHoldForRequestsAtTheSameMoment(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	account := owner.serviceAccount("ci", owner.role("viewer"))
	in.exec(`INSERT INTO roles (organization_id, key, name, permissions) SELECT $1, 'custom-' || n, 'Role ' || n, '{org:read}' FROM generate_series(1, 48) n`, owner.org)
	in.exec(`INSERT INTO api_keys (organization_id, service_account_id, name, prefix, secret_hash, scopes, expires_at)
		SELECT $1, $2, 'key', 'pcl_' || n, '\x00', '{org:read}', now() + interval '1 day' FROM generate_series(1, 8) n`, owner.org, account)
	var roles, keys []func() response
	for i := range 4 {
		roles = append(roles, func() response {
			return owner.send("POST", owner.within("/roles"), object{"name": fmt.Sprintf("Late %d", i), "permissions": []string{"org:read"}})
		})
		keys = append(keys, func() response {
			return owner.send("POST", owner.within("/service-accounts/"+account+"/keys"), owner.serviceKeyBody(authz.Set{authz.ObjectRead}, nil))
		})
	}
	for name, requests := range map[string][]func() response{"roles": roles, "keys": keys} {
		if got := statuses(owner.together(requests...)); got != "201 201 limit_reached limit_reached" {
			t.Errorf("%s: %s", name, got)
		}
	}
}

func TestChangesThatExcludeEachOther(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	vera := owner.join("vera", "viewer")
	team, access := owner.team("Design"), owner.within("/projects/app/access")
	viewer := owner.role("viewer")
	give := func() response {
		return owner.send("POST", access, object{"holder": object{"type": "team", "id": team}, "role_id": viewer})
	}
	if got := statuses(owner.together(give, give)); got != "201 access_exists" {
		t.Errorf("giving access twice: %s", got)
	}
	for range 5 {
		role := owner.customRole("Short", authz.ProjectRead)
		answers := owner.together(
			func() response { return owner.send("DELETE", owner.within("/roles/"+role), nil) },
			func() response {
				return owner.send("PATCH", owner.within("/members/"+vera.userID), object{"role_id": role})
			})
		if got := statuses(answers); got != "200 role_in_use" && got != "204 validation_failed" {
			t.Errorf("deleting a role while it is given: %s", got)
		}
		owner.want(200, "PATCH", owner.within("/members/"+vera.userID), object{"role_id": viewer})
		in.exec(`DELETE FROM roles WHERE organization_id = $1`, owner.org)
	}
	answers := owner.together(
		func() response { return owner.send("DELETE", owner.within("/members/"+vera.userID), nil) },
		func() response { return owner.send("PUT", owner.within("/teams/"+team+"/members/"+vera.userID), nil) })
	if got := statuses(answers); got != "204 204" && got != "204 not_found" {
		t.Errorf("removing a member who joins a team: %s", got)
	}
	if n := in.count(`SELECT count(*) FROM team_members`); n != 0 {
		t.Error("someone who left is in a team")
	}
}

func TestTheLastOwnerStaysWhenBothGoAtOnce(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	ada := owner.colleague("ada", "owner")
	member := func(who tenant) string { return owner.within("/members/" + who.userID) }
	for _, r := range []struct{ name, method, want string }{
		{"stepping down", "PATCH", "200 last_owner"}, {"leaving", "DELETE", "204 last_owner"},
	} {
		body := map[string]any{"PATCH": object{"role_id": owner.role("viewer")}}[r.method]
		answers := owner.together(
			func() response { return owner.send(r.method, member(owner), body) },
			func() response { return ada.send(r.method, member(ada), body) })
		if got := statuses(answers); got != r.want {
			t.Errorf("both owners %s: %s, want %s", r.name, got, r.want)
		}
		if n := in.count(`SELECT count(*) FROM memberships m JOIN roles r ON r.id = m.role_id WHERE m.organization_id = $1 AND r.key = 'owner'`, owner.org); n != 1 {
			t.Errorf("%d owners after %s", n, r.name)
		}
		in.exec(`UPDATE memberships SET role_id = (SELECT id FROM roles WHERE key = 'owner') WHERE organization_id = $1`, owner.org)
	}
}

func TestTwoOwnersRemoveEachOther(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	ada := owner.colleague("ada", "owner")
	answers := owner.together(
		func() response { return owner.send("DELETE", owner.within("/members/"+ada.userID), nil) },
		func() response { return ada.send("DELETE", owner.within("/members/"+owner.userID), nil) })
	if got := statuses(answers); got != "204 not_found" {
		t.Errorf("answers = %s", got)
	}
	if n := in.count(`SELECT count(*) FROM memberships WHERE organization_id = $1`, owner.org); n != 1 {
		t.Errorf("%d owners stay", n)
	}
}

func TestAcceptingAnInvitationWhileItsRoleGoes(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner, guest := in.tenant("olive"), in.register("guest", nil)
	role := owner.customRole("Short", authz.ProjectRead)
	token := owner.want(201, "POST", owner.within("/invitations"), object{"email": guest.email, "role_id": role}).str("token")
	answers := owner.together(
		func() response { return owner.send("DELETE", owner.within("/roles/"+role), nil) },
		func() response { return guest.send("POST", "/auth/invitations/accept", object{"token": token}) })
	if got := statuses(answers); got != "200 role_in_use" {
		t.Errorf("answers = %s", got)
	}
	if got := owner.want(200, "GET", owner.within("/members"), nil).items("data", "role.name"); !slices.Equal(got, []string{"Owner", "Short"}) {
		t.Errorf("members have %v", got)
	}
}

func TestAKeyMadeWhileItsMakerGoesDoesNotComeBack(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	dave := owner.colleague("dave", "developer")
	body := object{"name": "late", "scopes": []string{"object:read"}, "expires_at": nil}
	for _, path := range []string{"/api-keys", "/s3-keys"} {
		for range 3 {
			answers := owner.together(
				func() response { return owner.send("DELETE", owner.within("/members/"+dave.userID), nil) },
				func() response { return dave.send("POST", owner.within(path), body) })
			if got := statuses(answers); got != "201 204" && got != "204 not_found" {
				t.Errorf("making a key at %s while leaving: %s", path, got)
			}
			owner.rejoins(dave, "developer")
		}
	}
	if n := in.count(`SELECT (SELECT count(*) FROM api_keys WHERE revoked_at IS NULL) + (SELECT count(*) FROM s3_access_keys WHERE revoked_at IS NULL)`); n != 0 {
		t.Errorf("%d keys work again after their maker came back", n)
	}
}

func TestAKeyStopsWithItsServiceAccount(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	account := owner.serviceAccount("ci", owner.role("viewer"))
	answers := owner.together(
		func() response { return owner.send("DELETE", owner.within("/service-accounts/"+account), nil) },
		func() response {
			return owner.send("POST", owner.within("/service-accounts/"+account+"/keys"), owner.serviceKeyBody(authz.Set{authz.ObjectRead}, nil))
		})
	if got := statuses(answers); got != "201 204" && got != "204 not_found" {
		t.Errorf("answers = %s", got)
	}
	if n := in.count(`SELECT count(*) FROM api_keys WHERE service_account_id IS NOT NULL`); n != 0 {
		t.Errorf("%d keys outlive their account", n)
	}
}

func (in *instance) inTurn(rows, held string, requests ...func() response) []response {
	in.t.Helper()
	release := in.holds(rows, held)
	answers := make([]response, len(requests))
	var running sync.WaitGroup
	for i, request := range requests {
		running.Go(func() { answers[i] = request() })
		in.wantWaiting(i + 1)
	}
	release()
	running.Wait()
	return answers
}

func TestAServiceAccountGoesWhileItsKeyMakesLinks(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	links := object{"bucket_id": owner.bucket, "key": "a.txt"}
	scopes := authz.Set{authz.ObjectRead, authz.SharesCreate, authz.SharesReadOwn, authz.SharesUpdateOwn, authz.SharesRevokeOwn}
	for name, r := range map[string]struct {
		method, held string
		answer       int
		body         object
	}{
		"make": {"POST", "buckets", 201, links}, "change": {"PATCH", "share_links", 200, object{"show_sender": true}}, "revoke": {"DELETE", "share_links", 204, nil},
	} {
		account := owner.serviceAccount(name, owner.role("developer"))
		_, token := owner.serviceKey(account, scopes, nil)
		robot := in.keyClient(token)
		link := robot.want(201, "POST", owner.sharing(""), links).str("id")
		path, held := owner.sharing("/"+link), link
		if r.held == "buckets" {
			path, held = owner.sharing(""), owner.bucket
		}
		request := func() response { return robot.send(r.method, path, r.body) }
		goes := owner.within("/service-accounts/" + account)
		answers := in.inTurn(r.held+` WHERE id = $1`, held, request, func() response { return owner.send("DELETE", goes, nil) })
		if answers[0].StatusCode != r.answer || answers[1].StatusCode != 204 {
			t.Errorf("%s a link: %d %s, and deleting the account: %d %s", name, answers[0].StatusCode, answers[0].body, answers[1].StatusCode, answers[1].body)
		}

		account = owner.serviceAccount(name+" late", owner.role("developer"))
		_, token = owner.serviceKey(account, scopes, nil)
		robot = in.keyClient(token)
		if r.held == "share_links" {
			path = owner.sharing("/" + robot.want(201, "POST", owner.sharing(""), links).str("id"))
		}
		made := in.count(`SELECT count(*) FROM share_links`)
		in.changesWhile(request, "service_accounts", account, `DELETE FROM service_accounts WHERE id = $1`, account).is(401, "unauthenticated")
		if n := in.count(`SELECT count(*) FROM share_links`); n != made {
			t.Errorf("%s a link without an account changed %d links to %d", name, made, n)
		}
	}
}

func TestAServiceAccountGoesWithTheFileOfItsLinks(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	for _, place := range []string{"file", "bucket"} {
		for _, first := range []string{"account", place} {
			name := place + "-and-" + first
			made := owner
			made.bucket = owner.want(201, "POST", owner.within("/projects/app/buckets"), object{"name": name, "visibility": "private"}).str("id")
			bucket := owner.within("/projects/app/buckets/" + made.bucket)
			made.want(201, "PUT", bucket+"/objects/content?key=a.txt", harmless)
			links := object{"bucket_id": made.bucket, "key": "a.txt"}
			account := owner.serviceAccount(name, owner.role("admin"))
			_, token := owner.serviceKey(account, authz.Set{authz.ObjectRead, authz.SharesCreate, authz.SharesReadAll, authz.SharesRevokeAll}, nil)
			robot := in.keyClient(token)
			for range 2 {
				robot.want(204, "DELETE", owner.sharing("/"+owner.want(201, "POST", owner.sharing(""), links).str("id")), nil)
				robot.want(201, "POST", owner.sharing(""), links)
			}
			last := robot.want(201, "POST", owner.sharing(""), links).str("id")
			gone := bucket + "/objects?key=a.txt"
			if place == "bucket" {
				owner.want(204, "DELETE", gone, nil)
				gone = bucket
			}
			requests := []func() response{
				func() response { return owner.send("DELETE", owner.within("/service-accounts/"+account), nil) },
				func() response { return owner.send("DELETE", gone, nil) },
			}
			if first != "account" {
				slices.Reverse(requests)
			}
			for _, answer := range in.inTurn(`share_links WHERE id = $1`, last, requests...) {
				if answer.StatusCode != 204 {
					t.Errorf("the account and the %s go, the %s first: %d %s", place, first, answer.StatusCode, answer.body)
				}
			}
		}
	}
	if n := in.count(`SELECT count(*) FROM share_links WHERE num_nonnulls(service_account_id, revoked_by_service_account_id, object_id) > 0`); n != 0 {
		t.Errorf("%d links still name an account or a file that is gone", n)
	}
}

func TestDeletingAServiceAccountLocksTheBucketsOfItsLinksFirst(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	links := object{"bucket_id": owner.bucket, "key": "a.txt"}
	for _, r := range []struct{ held, change string }{
		{"buckets", `UPDATE share_links SET downloads = 1 WHERE bucket_id = $1`},
		{"service_accounts", `UPDATE buckets SET quota_bytes = 1000 WHERE id = $1`},
	} {
		for _, link := range []string{"made", "revoked"} {
			account := owner.serviceAccount(link+" with "+r.held, owner.role("admin"))
			_, token := owner.serviceKey(account, authz.Set{authz.ObjectRead, authz.SharesCreate, authz.SharesReadAll, authz.SharesRevokeAll}, nil)
			robot, held := in.keyClient(token), map[string]string{"buckets": owner.bucket, "service_accounts": account}[r.held]
			if link == "made" {
				robot.want(201, "POST", owner.sharing(""), links)
			} else {
				robot.want(204, "DELETE", owner.sharing("/"+owner.want(201, "POST", owner.sharing(""), links).str("id")), nil)
			}
			in.changesWhile(func() response { return owner.send("DELETE", owner.within("/service-accounts/"+account), nil) }, r.held, held, r.change, owner.bucket).is(204, "")
		}
	}
}

func TestAcceptingAnInvitationWhileItIsSentAgain(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner, known := in.tenant("olive"), in.register("known", nil)
	viewer := owner.role("viewer")
	for email, accept := range map[string]func(token string) response{
		known.email: func(token string) response {
			return known.send("POST", "/auth/invitations/accept", object{"token": token})
		},
		"new@example.test": func(token string) response {
			return in.visitor().send("POST", "/auth/register", object{"email": "new@example.test", "name": "New", "password": secret, "invitation_token": token})
		},
	} {
		invite := func() response {
			return owner.send("POST", owner.within("/invitations"), object{"email": email, "role_id": viewer})
		}
		accounts, first := in.count(`SELECT count(*) FROM users`), invite().str("token")
		answers := in.inTurn(`organizations WHERE id = $1`, owner.org, invite, func() response { return accept(first) })
		answers[0].is(201, "")
		answers[1].is(404, "invitation_invalid")
		if n := in.count(`SELECT count(*) FROM users`); n != accounts {
			t.Errorf("%s got an account with a replaced invitation", email)
		}
		second := answers[0].str("token")
		answers = in.inTurn(`organizations WHERE id = $1`, owner.org, func() response { return accept(second) }, invite)
		if answers[0].StatusCode >= 300 {
			t.Errorf("%s accepts first = %d %s", email, answers[0].StatusCode, answers[0].body)
		}
		answers[1].is(409, "already_member")
	}
}

func TestAcceptingAnInvitationWhileItsSenderIsDemoted(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner, guest := in.tenant("olive"), in.register("guest", nil)
	ada := owner.colleague("ada", "admin")
	token := ada.want(201, "POST", owner.within("/invitations"), object{"email": guest.email, "role_id": owner.role("viewer")}).str("token")
	answers := in.inTurn(`organizations WHERE id = $1`, owner.org,
		func() response {
			return owner.send("PATCH", owner.within("/members/"+ada.userID), object{"role_id": owner.role("viewer")})
		},
		func() response { return guest.send("POST", "/auth/invitations/accept", object{"token": token}) })
	answers[0].is(200, "")
	answers[1].is(404, "invitation_invalid")
	if n := in.count(`SELECT count(*) FROM memberships WHERE organization_id = $1 AND user_id = $2`, owner.org, guest.userID); n != 0 {
		t.Error("the guest joined with an invitation that no longer counts")
	}
}

func TestSomethingNewInAProjectThatIsDeleted(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	account := owner.within("/service-accounts/" + owner.serviceAccount("ci", owner.role("developer")))
	team, reads := owner.team("Design"), authz.Set{authz.ObjectRead}
	short := func(name string) tenant {
		short := owner
		short.project = owner.want(201, "POST", owner.within("/projects"), object{"name": name, "slug": name}).str("id")
		short.bucket = owner.want(201, "POST", owner.within("/projects/"+name+"/buckets"), object{"name": name, "visibility": "private"}).str("id")
		return short
	}
	for i, r := range []struct {
		path, gone string
		body       func(tenant) object
	}{
		{"/projects/{project}/access", "projects", func(tenant) object {
			return object{"holder": object{"type": "team", "id": team}, "role_id": owner.role("viewer")}
		}},
		{"/api-keys", "projects", func(tn tenant) object {
			return object{"name": "late", "scopes": reads, "project_id": tn.project, "expires_at": nil}
		}},
		{"/api-keys", "buckets", func(tn tenant) object {
			return object{"name": "late", "scopes": reads, "bucket_id": tn.bucket, "expires_at": nil}
		}},
		{"/s3-keys", "buckets", func(tn tenant) object {
			return object{"name": "late", "scopes": reads, "bucket_id": tn.bucket, "expires_at": nil}
		}},
		{account[len(owner.within("")):] + "/keys", "projects", func(tn tenant) object {
			return owner.serviceKeyBody(reads, object{"project_id": tn.project})
		}},
		{account[len(owner.within("")):] + "/s3-keys", "buckets", func(tn tenant) object {
			return object{"name": "late", "scopes": reads, "bucket_id": tn.bucket}
		}},
	} {
		place := short(fmt.Sprintf("short-%d", i))
		path, body, held := owner.within(strings.ReplaceAll(r.path, "{project}", place.project)), r.body(place), place.bucket
		if r.gone == "projects" {
			in.exec(`DELETE FROM buckets WHERE id = $1`, place.bucket)
			held = place.project
		}
		answer := in.changesWhile(func() response { return owner.send("POST", path, body) }, r.gone, held, `DELETE FROM `+r.gone+` WHERE id = $1`, held)
		answer.is(404, "not_found")
		if !strings.Contains(string(answer.body), "This "+strings.TrimSuffix(r.gone, "s")+" ") {
			t.Errorf("%s without its place in %s = %s", r.path, r.gone, answer.body)
		}
	}
	id, token := owner.key(authz.Set{authz.ObjectRead, authz.SharesCreate}, nil)
	in.changesWhile(func() response {
		return in.keyClient(token).send("POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": "a.txt"})
	}, "buckets", owner.bucket, `DELETE FROM api_keys WHERE id = $1`, id).is(404, "not_found")
	if n := in.count(`SELECT (SELECT count(*) FROM project_access) + (SELECT count(*) FROM api_keys) + (SELECT count(*) FROM s3_access_keys) + (SELECT count(*) FROM share_links)`); n != 0 {
		t.Errorf("%d new things in a place that is gone", n)
	}
}
