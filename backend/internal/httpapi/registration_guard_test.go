package httpapi_test

import (
	"slices"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/quotas"
)

const (
	storageDefault = "PARCEL_ORGANIZATION_QUOTA_BYTES"
	filesDefault   = "PARCEL_ORGANIZATION_QUOTA_OBJECTS"
)

var withoutDefaults = []string{storageDefault + "=", filesDefault + "="}

func TestRegistrationStaysClosedWithoutLimits(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		settings []string
		missing  []string
	}{
		"nothing is set":               {withoutDefaults, []string{storageDefault, filesDefault}},
		"files are missing":            {[]string{filesDefault + "="}, []string{filesDefault}},
		"storage is missing":           {[]string{storageDefault + "="}, []string{storageDefault}},
		"only personal workspaces are": {append(slices.Clone(withoutDefaults), "PARCEL_PERSONAL_QUOTA_BYTES=5", "PARCEL_PERSONAL_QUOTA_OBJECTS=5"), []string{storageDefault, filesDefault}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in, admin, idp := startWithProvider(t)
			in.boot(tc.settings...)
			registration := func(configured, effective string, missing []string) {
				t.Helper()
				if mode := in.visitor().want(200, "GET", "/auth/config", nil).str("registration"); mode != effective {
					t.Errorf("visitors see %s, want %s", mode, effective)
				}
				r := admin.want(200, "GET", "/admin/authentication", nil)
				if r.str("registration.configured") != configured || r.str("registration.effective") != effective || !slices.Equal(r.items("registration.missing", ""), missing) {
					t.Errorf("administrators see %s", r.body)
				}
			}
			registration("open", "invite_only", tc.missing)
			account := object{"email": "eve@example.test", "password": secret, "name": "Eve"}
			in.visitor().refused(403, "registration_closed", "POST", "/auth/register", account)
			account["setup_token"] = setupToken
			in.visitor().refused(403, "registration_closed", "POST", "/auth/register", account)
			stranger := in.visitor()
			stranger.wantStep("connect", idp.as("subject-eve", "eve@provider.test", true).signIn(stranger))
			if stranger.attempt().value("may_register") != false {
				t.Error("a provider offers to register")
			}
			stranger.refused(403, "registration_closed", "POST", "/auth/attempt/register", object{"name": "Eve"})

			owner := tenant{client: admin, org: admin.founds("team")}
			owner.join("guest", "viewer")
			admin.want(200, "GET", instanceOrganizations, nil)

			in.boot("PARCEL_REGISTRATION=invite_only")
			registration("invite_only", "invite_only", nil)
			in.boot("PARCEL_REGISTRATION=open", storageDefault+"=1000", filesDefault+"=10")
			registration("open", "open", nil)
			in.register("late", nil)
			stranger.want(201, "POST", "/auth/attempt/register", object{"name": "Eve"})
		})
	}
}

func TestTheFirstAccountDoesNotNeedLimits(t *testing.T) {
	t.Parallel()
	in := start(t, withoutDefaults...)
	if mode := in.visitor().want(200, "GET", "/auth/config", nil).str("registration"); mode != "setup" {
		t.Errorf("registration = %s", mode)
	}
	in.firstAccount().want(200, "GET", "/admin/authentication", nil)
}

func TestRegistrationClosesWhenAnotherServerDropsTheLimits(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	in.register("early", nil)
	stranger := in.visitor()
	stranger.wantStep("connect", idp.as("subject-eve", "eve@provider.test", true).signIn(stranger))

	bytes := int64(1000)
	if err := quotas.New(in.pool, quotas.Defaults{Organization: quotas.Limits{Bytes: &bytes}}, []int32{75}).Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if mode := in.visitor().want(200, "GET", "/auth/config", nil).str("registration"); mode != "invite_only" {
		t.Errorf("visitors see %s", mode)
	}
	if r := admin.want(200, "GET", "/admin/authentication", nil); r.str("registration.configured") != "open" || r.str("registration.effective") != "invite_only" ||
		!slices.Equal(r.items("registration.missing", ""), []string{filesDefault}) {
		t.Errorf("administrators see %s", r.body)
	}
	in.visitor().refused(403, "registration_closed", "POST", "/auth/register", object{"email": "late@example.test", "password": secret, "name": "Late"})
	stranger.refused(403, "registration_closed", "POST", "/auth/attempt/register", object{"name": "Eve"})

	in.boot()
	in.register("late", nil)
	stranger.want(201, "POST", "/auth/attempt/register", object{"name": "Eve"})
}
