package httpapi_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/openid/openidtest"
)

func TestAdministeringProviders(t *testing.T) {
	t.Parallel()
	idp, second := openidtest.Start(t), openidtest.Start(t)
	in := start(t, "PARCEL_OIDC_PRIVATE_ORIGINS="+idp.Issuer+","+second.Issuer)
	admin := in.firstAccount()
	overview := admin.want(200, "GET", "/admin/authentication", nil)
	if overview.value("password.accounts") != float64(1) || len(overview.value("providers").([]any)) != 0 {
		t.Errorf("authentication = %s", overview.body)
	}
	body := admin.newProvider(idp, "Keycloak")
	created := admin.want(201, "POST", identityProviders, body)
	id := created.str("id")
	target := identityProviders + "/" + id
	if created.value("enabled") != false || created.str("redirect_url") != appOrigin+"/api/v1/auth/providers/"+id+"/callback" || strings.Contains(string(created.body), openidtest.ClientSecret) {
		t.Errorf("provider = %s", created.body)
	}
	if len(in.visitor().want(200, "GET", "/auth/config", nil).value("oidc_providers").([]any)) != 0 {
		t.Error("a new provider has a button before it is on")
	}
	in.visitor().refused(404, "not_found", "POST", "/auth/providers/"+id+"/start", object{})
	in.visitor().refused(404, "not_found", "POST", "/auth/providers/not-a-uuid/start", object{})

	admin.refused(409, "provider_id_used", "POST", identityProviders, object{
		"id": id, "name": "Other", "kind": "oidc", "issuer": second.Issuer, "client_id": "x", "client_secret": "y"})
	admin.refused(409, "provider_exists", "POST", identityProviders, admin.newProvider(idp, "Again"))
	for field, value := range map[string]any{
		"issuer": "http://id.example.com", "kind": "saml", "client_id": "two words", "client_secret": "", "name": " ", "id": "mine",
	} {
		wrong := admin.newProvider(second, "Second")
		wrong[field] = value
		if r := admin.refused(422, "validation_failed", "POST", identityProviders, wrong); !strings.Contains(string(r.body), `"`+field+`"`) {
			t.Errorf("a wrong %s = %s", field, r.body)
		}
	}
	google := admin.newProvider(second, "Google")
	google["kind"] = "google"
	admin.refused(422, "validation_failed", "POST", identityProviders, google)
	delete(google, "issuer")
	if issuer := admin.want(201, "POST", identityProviders, google).str("issuer"); issuer != "https://accounts.google.com" {
		t.Errorf("Google's issuer = %s", issuer)
	}

	changed := admin.want(200, "PATCH", target, object{"name": "Company", "enabled": true})
	if changed.str("name") != "Company" || changed.value("enabled") != true || changed.str("client_id") != openidtest.ClientID {
		t.Errorf("changed = %s", changed.body)
	}
	admin.want(200, "PATCH", target, object{"client_secret": "rotated-secret-of-the-provider"})
	browser := in.visitor()
	p := signInProvider{Provider: idp, in: in, admin: admin, id: id}
	browser.wantStep("refused provider_failed", p.signIn(browser))
	admin.want(200, "PATCH", target, object{"client_secret": openidtest.ClientSecret})
	browser.wantStep("connect", p.signIn(browser))
	admin.refused(400, "malformed_json", "PATCH", target, object{"issuer": second.Issuer})
	admin.refused(422, "validation_failed", "PATCH", target, object{"client_id": ""})
	admin.refused(404, "not_found", "GET", identityProviders+"/"+admin.userID, nil)

	admin.want(204, "DELETE", target, nil)
	admin.refused(404, "not_found", "GET", target, nil)
	browser.wantStep("none", browser.step())
	trail := in.text(`SELECT string_agg(action || metadata::text, ' ' ORDER BY created_at) FROM audit_events WHERE action LIKE 'identity_provider.%' AND resource_id = $1`, id)
	for _, want := range []string{"identity_provider.create", "identity_provider.update", "identity_provider.delete", `"client_secret_changed": true`, `"enabled": true`} {
		if !strings.Contains(trail, want) {
			t.Errorf("the audit log lacks %s: %s", want, trail)
		}
	}
	if strings.Contains(trail+in.logs.String(), "rotated-secret") || strings.Contains(trail, openidtest.ClientSecret) {
		t.Error("a client secret is in the audit log or the server log")
	}
}

func TestTurningAProviderOff(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	target := identityProviders + "/" + idp.id
	mira, olive := idp.registers("mira"), in.register("olive", nil)
	browser := in.visitor()
	browser.wantStep("connect", idp.as("subject-olive", "olive@provider.test", true).signIn(browser))
	browser.want(200, "POST", "/auth/attempt/connect", object{"email": olive.email, "password": secret})
	phone := in.visitor()
	phone.wantStep("signed_in", idp.signIn(phone))
	if r := admin.want(200, "GET", target, nil); r.value("accounts") != float64(2) || r.value("accounts_without_another_way") != float64(1) || r.value("last_sign_in_at") == nil {
		t.Errorf("provider = %s", r.body)
	}
	waiting, connecting := in.visitor(), in.visitor()
	callback := idp.departs(waiting)
	connecting.wantStep("connect", idp.as("subject-new", "new@provider.test", true).signIn(connecting))
	idp.as("subject-olive", "olive@provider.test", true)

	admin.want(200, "PATCH", target, object{"enabled": false})
	mira.refused(401, "unauthenticated", "GET", "/me", nil)
	phone.refused(401, "unauthenticated", "GET", "/me", nil)
	olive.want(200, "GET", "/me", nil)
	browser.want(200, "GET", "/me", nil)
	waiting.arrives(callback)
	waiting.wantStep("none", waiting.step())
	waiting.refused(401, "unauthenticated", "GET", "/me", nil)
	connecting.refused(409, "sign_in_stopped", "POST", "/auth/attempt/register", object{"name": "New"})
	connecting.refused(409, "sign_in_stopped", "POST", "/auth/attempt/connect", object{"email": olive.email, "password": secret})
	in.visitor().refused(404, "not_found", "POST", "/auth/providers/"+idp.id+"/start", object{})
	if n := len(admin.want(200, "GET", "/me/providers", nil).value("data").([]any)); n != 0 {
		t.Errorf("%d providers are listed while it is off", n)
	}
	admin.want(200, "PATCH", target, object{"enabled": true})
	phone.wantStep("signed_in", idp.signIn(phone))
	if phone.signedInAs() != olive.userID {
		t.Error("the connection did not survive")
	}
	admin.want(204, "DELETE", target, nil)
	phone.refused(401, "unauthenticated", "GET", "/me", nil)
	if in.count(`SELECT count(*) FROM users`) != 3 || in.count(`SELECT count(*) FROM user_identities`) != 0 {
		t.Error("removing a provider removes its connections and keeps the accounts")
	}
}

func TestAnAdministratorKeepsAWayIn(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	mira := idp.registers("mira")
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, mira.userID)
	target := identityProviders + "/" + idp.id
	mira.refused(409, "last_sign_in_method", "PATCH", target, object{"enabled": false})
	mira.refused(409, "last_sign_in_method", "DELETE", target, nil)
	mira.want(200, "PATCH", target, object{"enabled": true, "name": "Still on"})
	if admin.want(200, "GET", target, nil).value("enabled") != true {
		t.Error("a refused change was applied")
	}
	mira.want(204, "POST", "/me/password", object{"new_password": secret})
	mira.want(200, "PATCH", target, object{"enabled": false})
	mira.want(200, "GET", "/me", nil)
}

func TestTryingProvidersOverTheAPI(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	connection := object{"kind": "oidc", "issuer": idp.Issuer, "client_id": openidtest.ClientID, "client_secret": openidtest.ClientSecret}
	results := func(r response) string { return strings.Join(r.items("checks", "result"), " ") }
	if got := results(admin.want(200, "POST", identityProviders+"/"+idp.id+"/test", nil)); got != "passed passed passed" {
		t.Errorf("the saved provider: %s", got)
	}
	if got := results(admin.want(200, "POST", identityProviders+"/test", connection)); got != "passed passed passed" {
		t.Errorf("the typed provider: %s", got)
	}
	connection["client_secret"] = "wrong"
	r := admin.want(200, "POST", identityProviders+"/test", connection)
	if results(r) != "passed passed failed" || r.str("checks.2.reason") != "client_refused" {
		t.Errorf("a wrong secret: %s", r.body)
	}
	connection["issuer"] = strings.Replace(idp.Issuer, "http://", "https://", 1)
	if r := admin.want(200, "POST", identityProviders+"/test", connection); r.str("checks.0.reason") != "private_address" {
		t.Errorf("a private address: %s", r.body)
	}
	if n := in.count(`SELECT count(*) FROM identity_providers`); n != 1 {
		t.Errorf("a test saved something: %d providers", n)
	}
	tried := func(id, name, issuer, result string) string {
		return "user " + admin.userID + " identity_provider " + id + name + ` {"issuer": "` + issuer + `", "result": "` + result + `", "client_id": "` + openidtest.ClientID + `"}`
	}
	want := strings.Join([]string{
		tried(idp.id+" ", "Keycloak", idp.Issuer, "passed"), tried("", idp.Issuer, idp.Issuer, "passed"), tried("", idp.Issuer, idp.Issuer, "client_refused"),
		tried("", connection["issuer"].(string), connection["issuer"].(string), "private_address"),
	}, ", ")
	if got := in.recorded("identity_provider.test"); got != want {
		t.Errorf("recorded = %s, want %s", got, want)
	}
	admin.limited(identityProviders+"/test", connection)
}

func TestAProviderThatIsDown(t *testing.T) {
	t.Parallel()
	in, admin, _ := startWithProvider(t)
	body := admin.newProvider(openidtest.Start(t), "Internal")
	body["issuer"] = "https://127.0.0.1:1"
	id := admin.want(201, "POST", identityProviders, body).str("id")
	admin.want(200, "PATCH", identityProviders+"/"+id, object{"enabled": true})
	in.visitor().refused(502, "provider_unavailable", "POST", "/auth/providers/"+id+"/start", object{})
	if n := in.count(`SELECT count(*) FROM sign_in_attempts`); n != 0 {
		t.Errorf("%d attempts for a provider that is down", n)
	}
	in.visitor().want(200, "POST", "/auth/login", object{"email": admin.email, "password": secret})
}

func TestClientSecretsSurviveANewServerKey(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	idp.registers("mira")
	works := func(want string) {
		t.Helper()
		browser := in.visitor()
		browser.wantStep(want, idp.signIn(browser))
	}
	old, next := in.env["PARCEL_SECRET_KEY"], strings.Repeat("n", 32)
	in.boot("PARCEL_SECRET_KEY="+next, "PARCEL_SECRET_KEY_PREVIOUS="+old)
	works("signed_in")
	in.boot("PARCEL_SECRET_KEY_PREVIOUS=")
	works("signed_in")
	in.boot("PARCEL_SECRET_KEY=" + strings.Repeat("z", 32))
	if r := in.visitor().send("POST", "/auth/providers/"+idp.id+"/start", object{}); r.StatusCode != http.StatusInternalServerError {
		t.Errorf("a secret sealed with a lost key = %d %s", r.StatusCode, r.body)
	}
}

func TestProviderIDsInCapitalLetters(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	capitals := func(id string) string { return identityProviders + "/" + strings.ToUpper(id) }
	admin.want(200, "PATCH", capitals(idp.id), object{"client_secret": openidtest.ClientSecret})
	browser := in.visitor()
	browser.wantStep("connect", idp.signIn(browser))
	browser.want(200, "POST", "/auth/attempt/connect", object{"email": admin.email, "password": secret})
	callback := idp.departs(browser)
	callback.Path = strings.Replace(callback.Path, idp.id, strings.ToUpper(idp.id), 1)
	browser.arrives(callback)
	browser.want(204, "DELETE", "/me/providers/"+strings.ToUpper(idp.id), nil)
	if n := in.count(`SELECT count(*) FROM audit_events WHERE metadata ->> 'provider_id' = $1`, idp.id); n != 3 {
		t.Errorf("%d audit events have the ID of the provider, want 3", n)
	}

	other := openidtest.Start(t)
	in.boot("PARCEL_OIDC_PRIVATE_ORIGINS=" + idp.Issuer + "," + other.Issuer)
	provider := admin.newProvider(other, "Other")
	id := provider["id"].(string)
	provider["id"] = strings.ToUpper(id)
	if got := admin.want(201, "POST", identityProviders, provider).str("id"); got != id {
		t.Errorf("id = %s, want %s", got, id)
	}
	for _, r := range []response{admin.want(200, "POST", capitals(id)+"/test", nil), admin.want(200, "POST", capitals(idp.id)+"/test", nil)} {
		if strings.Contains(string(r.body), `"failed"`) {
			t.Errorf("test = %s", r.body)
		}
	}
}

func TestAProviderThatSendsTheTimeMustKeepSendingIt(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	target := identityProviders + "/" + idp.id
	required := func(want bool, when string) {
		t.Helper()
		for name, got := range map[string]any{
			"provider": admin.want(200, "GET", target, nil).value("requires_auth_time"),
			"list":     admin.want(200, "GET", "/admin/authentication", nil).value("providers.0.requires_auth_time"),
		} {
			if got != want {
				t.Errorf("%s: requires_auth_time of the %s = %v", when, name, got)
			}
		}
	}
	told := func() int { return strings.Count(in.logs.String(), "sends auth_time") }

	stranger := in.visitor()
	stranger.wantStep("refused email_unverified", idp.as("subject-stranger", "stranger@provider.test", false).signIn(stranger))
	required(false, "before")
	if told() != 0 {
		t.Error("the log says that the provider sends the time, but it did not")
	}
	idp.SignInAs(openidtest.Claims{"sub": "subject-stranger", "email": "stranger@provider.test", "auth_time": time.Now().Unix()})
	for range 2 {
		stranger.wantStep("refused email_unverified", idp.signIn(stranger))
	}
	required(true, "after a sign-in with the time")
	if told() != 1 || !strings.Contains(in.logs.String(), `"level":"INFO","msg":"a sign-in provider sends auth_time and has to send it from now on","request_id"`) ||
		!strings.Contains(in.logs.String(), `"provider_id":"`+idp.id+`"`) {
		t.Errorf("the log tells it %d times: %s", told(), in.logs)
	}
	admin.refused(400, "malformed_json", "PATCH", target, object{"requires_auth_time": false})
	idp.turns(false)
	idp.turns(true)
	required(true, "after turning it off and on")

	admin.want(204, "DELETE", target, nil)
	again := admin.addProvider(idp.Provider, "Keycloak")
	target = identityProviders + "/" + again.id
	required(false, "after removing it and adding it again")
}
