package config

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func env(overrides map[string]string) func(string) (string, bool) {
	values := map[string]string{
		"PARCEL_DATABASE_URL": "postgres://parcel:hunter2@db/parcel",
		"PARCEL_SECRET_KEY":   strings.Repeat("k", 32),
		"PARCEL_STORAGE_PATH": "/data",
	}
	for name, value := range overrides {
		values[name] = value
	}
	return func(name string) (string, bool) {
		v, ok := values[name]
		return v, ok
	}
}

func TestLoadDefaults(t *testing.T) {
	c, err := Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Registration != RegistrationInviteOnly {
		t.Errorf("registration defaults to %q, want invite_only", c.Registration)
	}
	if c.ContentIsolated() {
		t.Error("content must not count as isolated when it shares the public origin")
	}
	if c.SecureCookies() {
		t.Error("cookies cannot be Secure over plain http")
	}
}

func TestLoadReportsEveryProblem(t *testing.T) {
	_, err := Load(env(map[string]string{
		"PARCEL_DATABASE_URL":        "",
		"PARCEL_SECRET_KEY":          "short",
		"PARCEL_PUBLIC_URL":          "https://parcel.example.com/app",
		"PARCEL_STORAGE_PATH":        "relative",
		"PARCEL_REGISTRATION":        "sometimes",
		"PARCEL_TRUSTED_PROXIES":     "10.0.0.0/8, nonsense",
		"PARCEL_SECRET_KEY_PREVIOUS": "short",
		"PARCEL_SESSION_TTL":         "1s",
		"PARCEL_CLAMAV_ADDR":         "clamav",
		"PARCEL_HASH_PROVIDER":       "homemade",
		"PARCEL_PUBLIC_EXPOSURE":     "open",
		"PARCEL_ATTACH_ENDPOINTS":    "all",

		"PARCEL_CLOUDFLARE_ATTESTATION":   "yes",
		"PARCEL_ATTACH_TRUSTED_ENDPOINTS": "https://s3.example.com, https://key:hunter2@storage.internal",
		"PARCEL_OIDC_PRIVATE_ORIGINS":     "https://id.example.com/realms/main",

		"PARCEL_ORGANIZATION_QUOTA_BYTES":  "0",
		"PARCEL_PERSONAL_QUOTA_OBJECTS":    "1.5",
		"PARCEL_ORGANIZATIONS_PER_ACCOUNT": "10001",
	}))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, name := range []string{
		"PARCEL_DATABASE_URL", "PARCEL_SECRET_KEY ", "PARCEL_PUBLIC_URL", "PARCEL_STORAGE_PATH",
		"PARCEL_REGISTRATION", "PARCEL_TRUSTED_PROXIES", "PARCEL_SECRET_KEY_PREVIOUS", "PARCEL_SESSION_TTL",
		"PARCEL_CLAMAV_ADDR", "PARCEL_HASH_PROVIDER", "PARCEL_PUBLIC_EXPOSURE", "PARCEL_CLOUDFLARE_ATTESTATION",
		"PARCEL_ATTACH_ENDPOINTS", "PARCEL_ATTACH_TRUSTED_ENDPOINTS has an entry, number 2,",
		"PARCEL_OIDC_PRIVATE_ORIGINS has an entry, number 1,", "PARCEL_ORGANIZATION_QUOTA_BYTES",
		"PARCEL_PERSONAL_QUOTA_OBJECTS", "PARCEL_ORGANIZATIONS_PER_ACCOUNT",
	} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error does not mention %s:\n%v", name, err)
		}
	}
	if strings.Contains(err.Error(), "hunter2") {
		t.Errorf("the error shows a password:\n%v", err)
	}
}

func TestPrivateProvidersNeedHTTPS(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]string{
		"https://ID.internal, http://127.0.0.1:8080, http://localhost:9000": "https://id.internal http://127.0.0.1:8080 http://localhost:9000",
		"http://id.internal": "",
		"http://10.0.0.5":    "",
	} {
		c, err := Load(env(map[string]string{"PARCEL_OIDC_PRIVATE_ORIGINS": value}))
		if got := strings.Join(c.OIDCPrivate, " "); err == nil && got != want || (err == nil) != (want != "") {
			t.Errorf("%s = %q %v", value, got, err)
		}
	}
}

func TestSecretsNeverPrint(t *testing.T) {
	c, err := Load(env(map[string]string{
		"PARCEL_STORAGE_DRIVER":       "s3",
		"PARCEL_S3_BUCKET":            "b",
		"PARCEL_S3_ACCESS_KEY_ID":     "id",
		"PARCEL_S3_SECRET_ACCESS_KEY": "s3cr3t",
	}))
	if err != nil {
		t.Fatal(err)
	}
	for _, verb := range []string{"%v", "%+v", "%s"} {
		out := fmt.Sprintf(verb, c)
		for _, leaked := range []string{"hunter2", "s3cr3t", "kkkk"} {
			if strings.Contains(out, leaked) {
				t.Errorf("%s leaks %q", verb, leaked)
			}
		}
	}
}

func TestSecretFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(path, []byte(strings.Repeat("f", 40)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(env(map[string]string{"PARCEL_SECRET_KEY": "", "PARCEL_SECRET_KEY_FILE": path}))
	if err != nil {
		t.Fatal(err)
	}
	if c.SecretKey.Reveal() != strings.Repeat("f", 40) {
		t.Error("secret file content was not trimmed and used")
	}
	if _, err := Load(env(map[string]string{"PARCEL_SECRET_KEY_FILE": path})); err == nil {
		t.Error("setting both the value and the file must fail")
	}
}

func TestQuotaNoticesAlwaysIncludeTheQuotaItself(t *testing.T) {
	t.Parallel()
	for value, want := range map[string][]int32{"": {75, 90, 100}, "80": {80, 100}, " 95, 50,95 ,100": {50, 95, 100}, "100": {100}, ",": {75, 90, 100}} {
		if c, err := Load(env(map[string]string{"PARCEL_QUOTA_NOTICE_PERCENTAGES": value})); err != nil || !slices.Equal(c.QuotaNotices, want) {
			t.Errorf("%q = %v: %v", value, c.QuotaNotices, err)
		}
	}
	for _, value := range []string{"0", "101", "-5", "7.5", "75%", "75;90", "all"} {
		if _, err := Load(env(map[string]string{"PARCEL_QUOTA_NOTICE_PERCENTAGES": value})); err == nil || !strings.Contains(err.Error(), "PARCEL_QUOTA_NOTICE_PERCENTAGES must be") {
			t.Errorf("%q is accepted: %v", value, err)
		}
	}
}

func TestPersonalWorkspacesFallBackToTheQuotaOfOrganizations(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		variables              map[string]string
		organization, personal Quota
	}{
		{nil, Quota{}, Quota{}},
		{map[string]string{"ORGANIZATION_QUOTA_BYTES": "50"}, Quota{Bytes: 50}, Quota{Bytes: 50}},
		{map[string]string{"ORGANIZATION_QUOTA_BYTES": "50", "ORGANIZATION_QUOTA_OBJECTS": "4", "PERSONAL_QUOTA_BYTES": "9"}, Quota{50, 4}, Quota{9, 4}},
		{map[string]string{"PERSONAL_QUOTA_OBJECTS": "3"}, Quota{}, Quota{Objects: 3}},
	} {
		variables := map[string]string{}
		for name, value := range tc.variables {
			variables["PARCEL_"+name] = value
		}
		c, err := Load(env(variables))
		if err != nil || c.OrganizationQuota != tc.organization || c.PersonalQuota != tc.personal {
			t.Errorf("%v = %v and %v: %v", tc.variables, c.OrganizationQuota, c.PersonalQuota, err)
		}
	}
}
