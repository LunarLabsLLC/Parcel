package httpapi_test

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan/clamav/clamavtest"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

const (
	dryRun = moderated + "/policy/dry-run"

	storedState = `SELECT hashtext(concat(
		(SELECT string_agg(p::text, '|') FROM moderation_policy p),
		(SELECT string_agg(b::text, '|' ORDER BY id) FROM buckets b),
		(SELECT string_agg(o::text, '|' ORDER BY id) FROM objects o),
		(SELECT string_agg(c::text, '|' ORDER BY id) FROM moderation_cases c),
		(SELECT string_agg(s::text, '|' ORDER BY organization_id) FROM organization_suspensions s),
		(SELECT string_agg(e::text, '|' ORDER BY id) FROM audit_events e)))`
)

func TestPolicyDryRunMatchesTheRealChange(t *testing.T) {
	t.Parallel()
	clamd := clamavtest.Start(t)
	in := start(t, attestable, "PARCEL_CLAMAV_ADDR="+clamd.Addr)
	admin := in.firstAccount()
	olive, bob, suspended := in.tenant("olive"), in.tenant("bob"), in.tenant("carl")
	for _, tn := range []tenant{olive, bob, suspended} {
		tn.publish()
		tn.put("old.txt", harmless)
	}
	in.scan()
	in.report(suspended.publicURL("old.txt"), "other")
	admin.act(admin.onlyCase(""), object{"action": "suspend_owner"})
	buckets := "/orgs/" + olive.org + "/projects/" + olive.project + "/buckets"
	olive.want(201, "POST", buckets, object{"name": "empty", "visibility": "public"})
	private := olive
	private.bucket = olive.want(201, "POST", buckets, object{"name": "private", "visibility": "private"}).str("id")
	private.put("old.txt", harmless)

	in.boot(withHashList(t, listed))
	olive.put("matched.txt", listed)
	olive.put("checked.txt", harmless)
	in.scan()
	bob.put("waiting.txt", harmless)

	visitor := in.visitor()
	signedChecked, signedWaiting := olive.share("checked.txt").signed, bob.share("waiting.txt").signed
	serves := func(url string) bool {
		t.Helper()
		return visitor.send("GET", url, nil).StatusCode == 200
	}
	served := func() map[string]bool {
		t.Helper()
		out := map[string]bool{}
		for _, tn := range []tenant{olive, bob, suspended, private} {
			for _, key := range []string{"old.txt", "matched.txt", "checked.txt", "waiting.txt"} {
				out[tn.publicURL(key)] = serves(tn.publicURL(key))
			}
		}
		return out
	}
	lost := func(from, to map[string]bool) float64 {
		n := 0.0
		for url := range from {
			if from[url] && !to[url] {
				n++
			}
		}
		return n
	}

	attest := object{"service": "cloudflare_csam", "statement": "Turned on for this zone."}
	previous := [3]string{"after_check", "after_check", "none"}
	var everOpened, everClosed bool
	for _, step := range []struct {
		change                      object
		public, signed, attestation string
	}{
		{object{"retention_days": 30}, "after_check", "after_check", "none"},
		{object{"public_exposure": "requires_hash_scanner"}, "after_check", "after_check", "none"},
		{object{"hash_scan_attestation": attest}, "after_check", "after_check", "no_effect"},
		{object{"scan_public": false}, "open", "closed", "in_effect"},
		{object{"hash_scan_attestation": nil}, "closed", "closed", "none"},
		{object{"public_exposure": "allowed"}, "open", "open", "none"},
		{object{"scan_public": true}, "after_check", "after_check", "none"},
		{object{"public_without_scan": "allow", "blocked_content_types": []string{"text/html"}}, "open", "open", "none"},
		{object{"public_exposure": "disabled", "scan_private": true, "max_object_bytes": 1000}, "closed", "closed", "none"},
	} {
		saved := admin.want(200, "GET", moderated+"/policy", nil)
		before, stored := served(), in.count(storedState)
		told := admin.want(200, "POST", dryRun, admin.policyChange(step.change))
		if in.count(storedState) != stored || !maps.Equal(served(), before) {
			t.Fatalf("%v: the dry run changed something", step.change)
		}
		after := [3]string{step.public, step.signed, step.attestation}
		for i, field := range []string{"public_buckets", "signed_links", "attestation"} {
			if told.str(field+".before") != previous[i] || told.str(field+".after") != after[i] {
				t.Errorf("%v: %s, want %s from %s to %s", step.change, told.body, field, previous[i], after[i])
			}
		}
		previous = after
		if told.value("policy.updated_at") != saved.value("updated_at") {
			t.Errorf("%v: updated_at is not that of the saved policy", step.change)
		}

		real := admin.setPolicy(step.change)
		for field := range told.value("policy").(map[string]any) {
			promised, applied := told.value("policy."+field), real.value(field)
			for _, value := range []any{promised, applied} {
				if attestation, found := value.(map[string]any); found {
					delete(attestation, "attested_at")
				}
			}
			if field != "updated_at" && !reflect.DeepEqual(promised, applied) {
				t.Errorf("%v: the dry run promised %s = %v, the change gave %v", step.change, field, promised, applied)
			}
		}
		now := served()
		opened, closed := lost(now, before), lost(before, now)
		if told.value("public_buckets.files_opening") != opened || told.value("public_buckets.files_closing") != closed {
			t.Errorf("%v: %s, but %v files opened and %v closed", step.change, told.body, opened, closed)
		}
		everOpened, everClosed = everOpened || opened > 0, everClosed || closed > 0
		if told.value("public_buckets.buckets") != 3.0 || told.value("public_buckets.organizations") != 2.0 {
			t.Errorf("%v: %s, want 3 buckets of 2 organizations", step.change, told.body)
		}
		for state, urls := range map[string][2]string{
			step.public: {olive.publicURL("checked.txt"), bob.publicURL("waiting.txt")},
			step.signed: {signedChecked, signedWaiting},
		} {
			if got, want := [2]bool{serves(urls[0]), serves(urls[1])}, [2]bool{state != "closed", state == "open"}; got != want {
				t.Errorf("%v: %s serves a checked and a waiting file: %v, want %v", step.change, state, got, want)
			}
		}
		if told.str("previews.before") != "open" || told.str("previews.after") != "open" {
			t.Errorf("%v: previews: %s", step.change, told.body)
		}
		olive.want(200, "GET", olive.preview("checked.txt"), nil)
	}
	if !everOpened || !everClosed {
		t.Error("no step opened or closed files, so the numbers were not tested")
	}
}

func TestOnlyBucketsThatCanBeSharedCountAsPublic(t *testing.T) {
	t.Parallel()
	_, source := newShelf(t, harmless, "a.txt", "b.txt")
	in := start(t, trusting(source["endpoint"]))
	admin := in.firstAccount()
	in.rule(buckets.LinkRules{AttachedFiles: true})
	olive := in.tenant("olive")
	olive.publish()
	olive.put("c.txt", harmless)
	attached := in.tenant("bob").attachTo(source)
	attached.synced("ready", 2)
	attached.publish()
	visitor := in.visitor()
	for _, tc := range []struct {
		open                          bool
		status                        int
		buckets, organizations, files float64
	}{{true, 200, 2, 2, 3}, {false, 404, 1, 1, 1}} {
		in.rule(buckets.LinkRules{AttachedFiles: tc.open})
		if r := visitor.send("GET", attached.publicURL("a.txt"), nil); r.StatusCode != tc.status {
			t.Errorf("open %v: a visitor gets %d", tc.open, r.StatusCode)
		}
		told := admin.want(200, "POST", dryRun, admin.policyChange(object{"public_exposure": "disabled"}))
		if told.value("public_buckets.buckets") != tc.buckets || told.value("public_buckets.organizations") != tc.organizations || told.value("public_buckets.files_closing") != tc.files {
			t.Errorf("open %v: dry run = %s", tc.open, told.body)
		}
		if r := admin.want(200, "GET", moderated+"/summary", nil); r.value("public_buckets") != tc.buckets || r.value("public_bucket_organizations") != tc.organizations {
			t.Errorf("open %v: summary = %s", tc.open, r.body)
		}
	}
}

func TestPolicyDryRunNeverPersists(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	owner.put("a.txt", harmless)
	owner.put("b.txt", harmless)
	visitor := in.visitor()

	disabled, oneDay := policy.Disabled, 1
	running, stop := context.WithCancel(t.Context())
	defer stop()
	var rehearsals sync.WaitGroup
	var finished, interrupted, overtaken atomic.Int64
	for range 4 {
		rehearsals.Go(func() {
			for n := 1; running.Err() == nil; n++ {
				ctx, cancel := running, context.CancelFunc(func() {})
				if n%3 == 0 {
					ctx, cancel = context.WithTimeout(running, time.Duration(n%20)*200*time.Microsecond)
				}
				var result policy.DryRun
				seen, err := in.app.API.Policy.Current(ctx)
				if err == nil {
					result, err = in.app.API.Policy.DryRun(ctx, policy.Change{ExpectedUpdatedAt: &seen.UpdatedAt, PublicExposure: &disabled, RetentionDays: &oneDay}, nil)
				}
				switch {
				case errors.Is(err, problem.Conflict("policy_changed", "")):
					overtaken.Add(1)
				case err != nil && ctx.Err() != nil:
					interrupted.Add(1)
				case err != nil:
					t.Errorf("dry run: %v", err)
				case result.Policy.PublicExposure != policy.Disabled || result.Policy.RetentionDays != 1 || result.PublicBuckets.FilesClosing != 2:
					t.Errorf("dry run = %+v", result)
				default:
					finished.Add(1)
				}
				cancel()
			}
		})
	}

	const changes = 40
	for n := 1; n <= changes; n++ {
		days := float64(100 + n)
		written := admin.setPolicy(object{"retention_days": 100 + n})
		read := admin.want(200, "GET", moderated+"/policy", nil)
		for _, r := range []response{written, read} {
			if r.value("retention_days") != days || r.str("public_exposure") != "allowed" {
				t.Errorf("change %d: policy = %s", n, r.body)
			}
		}
		visitor.want(200, "GET", owner.publicURL("a.txt"), nil)
		owner.put("b.txt", harmless)
	}
	stop()
	rehearsals.Wait()
	t.Logf("%d dry runs finished, %d were interrupted, %d were overtaken by a change", finished.Load(), interrupted.Load(), overtaken.Load())
	if finished.Load() == 0 || interrupted.Load() == 0 {
		t.Error("the dry runs did not overlap the changes")
	}
	if r := admin.want(200, "GET", moderated+"/policy", nil); r.value("retention_days") != 100.0+changes || r.str("public_exposure") != "allowed" {
		t.Errorf("policy = %s", r.body)
	}
	if got := in.count(`SELECT count(*) FROM audit_events WHERE action = 'moderation.policy_update' AND actor_type = 'user'`); got != changes {
		t.Errorf("%d audit events for %d changes", got, changes)
	}
}

func TestPolicyDryRunRefusesLikeTheRealChange(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_PUBLIC_EXPOSURE=requires_hash_scanner")
	admin := in.firstAccount()
	stored := in.count(storedState)
	for _, refusal := range []struct {
		status int
		code   string
		change object
	}{
		{409, "public_exposure_locked", object{"public_exposure": "allowed"}},
		{409, "attestation_forbidden", object{"hash_scan_attestation": object{"service": "cloudflare_csam", "statement": "Turned on for this zone."}}},
		{409, "no_scanner_configured", object{"scan_public": true}},
		{422, "validation_failed", object{"retention_days": 0}},
		{422, "validation_failed", object{}},
	} {
		change := admin.policyChange(refusal.change)
		told := admin.refused(refusal.status, refusal.code, "POST", dryRun, change)
		real := admin.refused(refusal.status, refusal.code, "PATCH", moderated+"/policy", change)
		if told.str("detail") != real.str("detail") {
			t.Errorf("the dry run says %q, the change %q", told.str("detail"), real.str("detail"))
		}
	}

	accepted, disable := 0, admin.policyChange(object{"public_exposure": "disabled"})
	last := admin.send("POST", dryRun, disable)
	for ; last.StatusCode == 200 && accepted < 200; last = admin.send("POST", dryRun, disable) {
		accepted++
	}
	if last.StatusCode != 429 || last.str("code") != "rate_limited" || last.Header.Get("Retry-After") == "" || accepted < 5 {
		t.Errorf("after %d dry runs: %d %s", accepted, last.StatusCode, last.body)
	}
	if in.count(storedState) != stored {
		t.Error("dry runs or refusals left something behind")
	}
	in.colleague("ada").want(200, "POST", dryRun, disable)
	admin.want(200, "POST", "/auth/login", object{"email": admin.email, "password": secret})
	if r := admin.setPolicy(object{"public_exposure": "disabled"}); !slices.Equal(r.items("exposure.reasons", "code"), []string{"disabled_by_policy"}) {
		t.Errorf("policy = %s", r.body)
	}
}
