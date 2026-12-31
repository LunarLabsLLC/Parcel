package httpapi_test

import (
	"regexp"
	"strings"
	"testing"
)

const endpointChanges = `FROM audit_events WHERE action = 'attachments.endpoints_update' AND organization_id IS NULL`

func TestChangesOfTheTrustedEndpointsAreRecorded(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	newest := func(column string) string {
		return in.text(`SELECT ` + column + ` ` + endpointChanges + ` ORDER BY created_at DESC LIMIT 1`)
	}
	recorded := func(want int, when string) {
		t.Helper()
		if got := in.count(`SELECT count(*) ` + endpointChanges); got != want {
			t.Fatalf("%s: %d entries, want %d", when, got, want)
		}
	}
	recorded(0, "nothing listed")

	const first = `{"endpoints": ["http://minio.internal:9000", "https://s3.example.com"], "only_trusted": true}`
	in.boot(trusting("https://s3.example.com,http://minio.internal:9000"))
	recorded(1, "two endpoints added")
	if before, after := newest(`metadata->>'before'`), newest(`metadata->>'after'`); before != `{"endpoints": [], "only_trusted": true}` || after != first {
		t.Errorf("before = %s, after = %s", before, after)
	}
	if who := newest(`actor_type || ' ' || actor_name || ' ' || resource_name`); who != "system Parcel PARCEL_ATTACH_TRUSTED_ENDPOINTS" {
		t.Errorf("entry = %s", who)
	}
	revision := newest(`metadata->>'revision'`)
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(revision) || !strings.Contains(in.logs.String(), revision) {
		t.Errorf("revision = %q, or the log does not have it", revision)
	}

	in.boot(trusting("http://minio.internal:9000,https://S3.example.com,https://s3.example.com"))
	recorded(1, "the same endpoints in another order")

	in.exec(`DELETE ` + endpointChanges)
	in.boot()
	recorded(0, "the same endpoints after their event expired")

	in.boot(trusting("https://s3.example.com"))
	recorded(1, "one endpoint removed")
	if before, after := newest(`metadata->>'before'`), newest(`metadata->>'after'`); before != first || strings.Contains(after, "minio") {
		t.Errorf("before = %s, after = %s", before, after)
	}
	in.boot("PARCEL_ATTACH_ENDPOINTS=public")
	recorded(2, "other endpoints allowed")
	if after := newest(`metadata->'after'->>'only_trusted'`); after != "false" {
		t.Errorf("only_trusted = %s", after)
	}
	in.boot()
	recorded(2, "the same setting after a restart")

	in.boot("PARCEL_ATTACH_ENDPOINTS=", trusting("https://s3.example.com,http://minio.internal:9000"))
	recorded(3, "back to the first setting")
	if again := newest(`metadata->>'revision'`); again != revision {
		t.Errorf("the same setting has revisions %s and %s", revision, again)
	}
	in.whileLocked(`SELECT 1 FROM attachment_settings FOR UPDATE`, nil, func() { in.boot(trusting("https://s3.example.com")) },
		`UPDATE attachment_settings SET trusted_endpoints = '{https://s3.example.com}'`)
	recorded(3, "another server that starts at the same moment")
	seen := owner.want(200, "GET", "/orgs/"+owner.org+"/audit-events?limit=100", nil)
	if strings.Contains(string(seen.body), "minio") || strings.Contains(string(seen.body), "endpoints_update") {
		t.Errorf("an organization sees the settings of the instance: %s", seen.body)
	}
}
