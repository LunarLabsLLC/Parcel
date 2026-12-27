package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan/clamav/clamavtest"
)

const replayed = "Idempotency-Replayed"

func (in *instance) colleague(name string) *client {
	in.t.Helper()
	c := in.register(name, nil)
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, c.userID)
	return c
}

func (in *instance) events(action string) int {
	in.t.Helper()
	return in.count(`SELECT count(*) FROM audit_events WHERE action = $1`, action)
}

func decisions(caseID string) string {
	return moderated + "/cases/" + caseID + "/actions"
}

func TestStaleDecisionIsRefused(t *testing.T) {
	t.Parallel()
	in := start(t, withHashList(t, listed))
	ada, bo := in.firstAccount(), in.colleague("bo")
	visitor := in.visitor()
	type page struct {
		tenant
		caseID, link string
	}
	scan := func(page) { in.scan() }
	for i, event := range []struct {
		name            string
		content         string
		before, happens func(page)
		field           string
		want            any
	}{
		{"another administrator quarantined the file", harmless, scan, func(p page) { bo.act(p.caseID, object{"action": "quarantine"}) }, "status", "quarantined"},
		{"another administrator removed the file", harmless, scan, func(p page) { bo.act(p.caseID, object{"action": "remove"}) }, "status", "removed"},
		{"another administrator placed a legal hold", harmless, scan, func(p page) { bo.act(p.caseID, object{"action": "place_hold"}) }, "legal_hold", true},
		{"another administrator suspended the owner", harmless, scan, func(p page) { bo.act(p.caseID, object{"action": "suspend_owner"}) }, "organization.suspended", true},
		{
			"another administrator lifted the suspension", harmless,
			func(p page) { in.scan(); bo.act(p.caseID, object{"action": "suspend_owner"}) },
			func(p page) { bo.want(204, "DELETE", bo.suspension(p.org), nil) }, "organization.suspended", false,
		},
		{"someone reported child abuse", harmless, scan, func(p page) { in.report(p.link, "child_safety") }, "category", "child_safety"},
		{"a scanner found a known hash", listed, func(page) {}, scan, "file.state", "quarantined"},
		{"the owner replaced the file", harmless, scan, func(p page) { p.put("a.txt", "another version") }, "content", "retained"},
		{"a new kind of write touched the case", harmless, scan, func(p page) {
			in.exec(`UPDATE moderation_cases SET source = source WHERE id = $1`, p.caseID)
		}, "status", "open"},
	} {
		p := page{tenant: in.tenant(fmt.Sprintf("owner%d", i))}
		p.publish()
		p.put("a.txt", event.content)
		p.link = p.publicURL("a.txt")
		in.report(p.link, "other")
		p.caseID = ada.onlyCase("?organization_id=" + p.org)
		event.before(p)
		seen := ada.want(200, "GET", moderated+"/cases/"+p.caseID, nil).str("updated_at")
		event.happens(p)

		now := ada.want(200, "GET", moderated+"/cases/"+p.caseID, nil)
		var current any
		if err := json.Unmarshal(now.body, &current); err != nil || now.value(event.field) != event.want {
			t.Fatalf("%s: %s, want %s to be %v", event.name, now.body, event.field, event.want)
		}
		served, stored := visitor.send("GET", p.link, nil).StatusCode, in.count(storedState)
		for _, action := range []string{"dismiss", "quarantine", "remove", "suspend_owner", "place_hold", "release_hold"} {
			r := ada.refused(409, "case_changed", "POST", decisions(p.caseID), object{"action": action, "note": "seen earlier", "expected_updated_at": seen})
			if !reflect.DeepEqual(r.value("current_case"), current) {
				t.Errorf("%s: a stale %s answers %s, want the case as it is now", event.name, action, r.body)
			}
		}
		if in.count(storedState) != stored {
			t.Errorf("%s: a stale decision changed something", event.name)
		}
		if got := visitor.send("GET", p.link, nil).StatusCode; got != served {
			t.Errorf("%s: the public link answered %d before the stale decisions and %d after", event.name, served, got)
		}
	}

	id := ada.onlyCase("?category=child_safety")
	ada.refused(422, "validation_failed", "POST", decisions(id), object{"action": "dismiss", "note": "no version"})
	stale := ada.refused(409, "case_changed", "POST", decisions(id), object{"action": "dismiss", "note": "x", "expected_updated_at": "2026-01-01T00:00:00Z"})
	ada.want(200, "POST", decisions(id), object{"action": "dismiss", "note": "read again", "expected_updated_at": stale.str("current_case.updated_at")})
}

func (in *instance) race(attempts int, send func(n int) response) (accepted []response, refused map[string]int) {
	in.t.Helper()
	answers := make([]response, attempts)
	var group sync.WaitGroup
	for n := range attempts {
		group.Go(func() { answers[n] = send(n) })
	}
	group.Wait()
	refused = map[string]int{}
	for _, r := range answers {
		if r.StatusCode < 300 {
			accepted = append(accepted, r)
		} else {
			refused[r.str("code")]++
		}
	}
	return accepted, refused
}

func TestOnlyOneOfSeveralDecisionsCounts(t *testing.T) {
	t.Parallel()
	in := start(t)
	admins := []*client{in.firstAccount(), in.colleague("bo")}
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	in.report(owner.publicURL("a.txt"), "other")
	id := admins[0].onlyCase("")
	seen := admins[0].decision(id, nil)["expected_updated_at"]
	accepted, refused := in.race(8, func(n int) response {
		return admins[n%2].send("POST", decisions(id), object{"action": []string{"dismiss", "quarantine"}[n%2], "note": "at once", "expected_updated_at": seen})
	})
	if len(accepted) != 1 || refused["case_changed"] != 7 {
		t.Fatalf("%d decisions were accepted and %v refused, want 1 and 7 case_changed", len(accepted), refused)
	}
	if got, want := admins[0].want(200, "GET", moderated+"/cases/"+id, nil).str("status"), accepted[0].str("status"); got != want {
		t.Errorf("the case is %s, but the accepted decision made it %s", got, want)
	}
	if n := in.events("moderation.dismiss") + in.events("moderation.quarantine"); n != 1 {
		t.Errorf("%d decisions in the audit log, want 1", n)
	}
}

func TestStaleSuspensionIsNotLifted(t *testing.T) {
	t.Parallel()
	in := start(t)
	ada, bo := in.firstAccount(), in.colleague("bo")
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	in.report(owner.publicURL("a.txt"), "other")
	id := ada.onlyCase("")
	bo.act(id, object{"action": "suspend_owner"})
	seen := ada.suspension(owner.org)
	bo.want(204, "DELETE", bo.suspension(owner.org), nil)
	bo.act(id, object{"action": "suspend_owner", "note": "it happened again"})

	r := ada.refused(409, "suspension_changed", "DELETE", seen, nil)
	if r.str("current_suspension.reason") != "it happened again" || r.str("current_suspension.organization_id") != owner.org {
		t.Errorf("answer = %s", r.body)
	}
	without, _, _ := strings.Cut(seen, "?")
	ada.refused(422, "validation_failed", "DELETE", without, nil)
	owner.refused(403, "organization_suspended", "GET", "/orgs/"+owner.org, nil)

	current := ada.suspension(owner.org)
	lifted := in.events("moderation.lift_suspension")
	ada.want(204, "DELETE", current, nil, "Idempotency-Key: lift-olive-1")
	if r := ada.want(204, "DELETE", current, nil, "Idempotency-Key: lift-olive-1"); r.Header.Get(replayed) != "true" {
		t.Errorf("headers = %v", r.Header)
	}
	ada.refused(422, "idempotency_key_reused", "DELETE", seen, nil, "Idempotency-Key: lift-olive-1")
	if got := in.events("moderation.lift_suspension") - lifted; got != 1 {
		t.Errorf("%d liftings in the audit log, want 1", got)
	}
	owner.want(200, "GET", "/orgs/"+owner.org, nil)
}

func TestStalePolicyIsRefused(t *testing.T) {
	t.Parallel()
	in := start(t, byDefault, attestable)
	ada, bo := in.firstAccount(), in.colleague("bo")
	ada.setPolicy(object{"public_exposure": "allowed"})
	owner := in.tenant("olive")
	owner.publish()
	owner.put("a.txt", harmless)
	visitor := in.visitor()
	visitor.want(200, "GET", owner.publicURL("a.txt"), nil)
	attestation := object{"service": "cloudflare_csam", "statement": "Turned on for this zone."}
	stale := []object{
		ada.policyChange(object{"public_exposure": "allowed"}),
		ada.policyChange(object{"public_exposure": "requires_hash_scanner", "hash_scan_attestation": attestation}),
		ada.policyChange(object{"retention_days": 30}),
	}
	bo.setPolicy(object{"public_exposure": "disabled"})

	stored := in.count(storedState)
	for _, change := range stale {
		for _, route := range [][2]string{{"PATCH", moderated + "/policy"}, {"POST", dryRun}} {
			r := ada.refused(409, "policy_changed", route[0], route[1], change)
			if r.str("current_policy.public_exposure") != "disabled" || r.value("current_policy.updated_at") != ada.want(200, "GET", moderated+"/policy", nil).value("updated_at") {
				t.Errorf("answer = %s", r.body)
			}
		}
	}
	for _, route := range [][2]string{{"PATCH", moderated + "/policy"}, {"POST", dryRun}} {
		ada.refused(422, "validation_failed", route[0], route[1], object{"public_exposure": "allowed"})
	}
	if in.count(storedState) != stored {
		t.Error("a stale change left something behind")
	}
	visitor.refused(403, "public_exposure_blocked", "GET", owner.publicURL("a.txt"), nil)

	same := ada.policyChange(object{"retention_days": 90})
	accepted, refused := in.race(6, func(int) response { return ada.send("PATCH", moderated+"/policy", same) })
	if len(accepted) != 1 || refused["policy_changed"] != 5 {
		t.Errorf("%d changes were accepted and %v refused, want 1 and 5 policy_changed", len(accepted), refused)
	}

	seen := ada.policyChange(object{"hash_scan_attestation": attestation})
	in.boot()
	if now := ada.policyChange(nil); now["expected_updated_at"] != seen["expected_updated_at"] {
		t.Error("a restart without other settings changed the version of the policy")
	}
	in.boot(withHashList(t, listed))
	ada.refused(409, "policy_changed", "PATCH", moderated+"/policy", seen)
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'moderation.policy_update' AND actor_type = 'system' AND metadata->'scanners' = '["hash_list"]'`); n != 1 {
		t.Errorf("%d audit events for the new scanner, want 1", n)
	}
}

func TestRepeatedDecisionIsReplayed(t *testing.T) {
	t.Parallel()
	in := start(t, byDefault, attestable)
	ada, bo := in.firstAccount(), in.colleague("bo")
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	in.report(owner.publicURL("a.txt"), "copyright")
	id := ada.onlyCase("")

	quarantine := ada.decision(id, object{"action": "quarantine"})
	first := ada.want(200, "POST", decisions(id), quarantine, "Idempotency-Key: decision-1")
	again := ada.want(200, "POST", decisions(id), quarantine, "Idempotency-Key: decision-1")
	if string(first.body) != string(again.body) || first.Header.Get(replayed) != "" || again.Header.Get(replayed) != "true" {
		t.Errorf("first = %s\nagain = %v %s", first.body, again.Header, again.body)
	}
	ada.refused(422, "idempotency_key_reused", "POST", decisions(id), object{"action": "dismiss", "note": "x", "expected_updated_at": first.str("updated_at")}, "Idempotency-Key: decision-1")
	ada.refused(409, "case_changed", "POST", decisions(id), quarantine, "Idempotency-Key: decision-2")

	bo.act(id, object{"action": "place_hold"})
	if r := ada.want(200, "POST", decisions(id), quarantine, "Idempotency-Key: decision-1"); r.value("legal_hold") != true {
		t.Errorf("a repeated decision shows an old case: %s", r.body)
	}
	bo.act(id, object{"action": "release_hold"})

	dismiss := ada.decision(id, object{"action": "dismiss"})
	accepted, refused := in.race(6, func(int) response {
		return ada.send("POST", decisions(id), dismiss, "Idempotency-Key: decision-3")
	})
	fresh := 0
	for _, r := range accepted {
		if r.Header.Get(replayed) == "" {
			fresh++
		}
		if r.str("status") != "dismissed" {
			t.Errorf("answer = %s", r.body)
		}
	}
	if len(accepted) != 6 || fresh != 1 {
		t.Errorf("%d of 6 equal requests succeeded, %d without a replay, refused %v", len(accepted), fresh, refused)
	}
	if q, d := in.events("moderation.quarantine"), in.events("moderation.dismiss"); q != 1 || d != 1 {
		t.Errorf("%d quarantines and %d dismissals in the audit log, want 1 and 1", q, d)
	}

	attest := ada.policyChange(object{"hash_scan_attestation": object{"service": "cloudflare_csam", "statement": "Turned on for this zone."}})
	accepted, refused = in.race(4, func(int) response {
		return ada.send("PATCH", moderated+"/policy", attest, "Idempotency-Key: attest-1")
	})
	if len(accepted) != 4 || in.events("moderation.hash_scan_attest") != 1 {
		t.Errorf("%d of 4 equal requests succeeded, refused %v, %d attestations in the audit log", len(accepted), refused, in.events("moderation.hash_scan_attest"))
	}
	bo.setPolicy(object{"public_exposure": "disabled"})
	if r := ada.want(200, "PATCH", moderated+"/policy", attest, "Idempotency-Key: attest-1"); r.str("public_exposure") != "disabled" || r.Header.Get(replayed) != "true" {
		t.Errorf("a repeated change shows an old policy: %s", r.body)
	}
	if n := in.count(`SELECT count(*) FROM idempotency_keys WHERE response_body IS NOT NULL`); n != 0 {
		t.Errorf("%d answers about cases or the policy are stored a second time", n)
	}
}

func TestDecisionWithALostAnswerIsReplayed(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	in.report(owner.publicURL("a.txt"), "other")
	id := admin.onlyCase("")
	decision := admin.decision(id, object{"action": "quarantine"})
	raw, err := json.Marshal(decision)
	if err != nil {
		t.Fatal(err)
	}

	blocker, err := in.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = blocker.Rollback(context.WithoutCancel(t.Context())) }()
	if _, err := blocker.Exec(t.Context(), `SELECT 1 FROM moderation_cases WHERE id = $1 FOR UPDATE`, id); err != nil {
		t.Fatal(err)
	}
	ctx, hangUp := context.WithCancel(t.Context())
	defer hangUp()
	var lost atomic.Bool
	var sender sync.WaitGroup
	sender.Go(func() {
		req := admin.request("POST", decisions(id), bytes.NewReader(raw), "Content-Type: application/json", "Idempotency-Key: lost-answer-1")
		res, err := admin.http.Do(req.WithContext(ctx))
		if err != nil {
			lost.Store(true)
			return
		}
		_ = res.Body.Close()
	})
	for in.count(`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`) == 0 {
		time.Sleep(5 * time.Millisecond)
	}
	hangUp()
	sender.Wait()
	if !lost.Load() {
		t.Fatal("the first request got its answer")
	}
	time.Sleep(200 * time.Millisecond)
	if err := blocker.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}

	r := admin.want(200, "POST", decisions(id), decision, "Idempotency-Key: lost-answer-1")
	if r.str("status") != "quarantined" || r.Header.Get(replayed) != "true" {
		t.Errorf("answer = %v %s", r.Header, r.body)
	}
	if n := in.events("moderation.quarantine"); n != 1 {
		t.Errorf("%d quarantines in the audit log, want 1", n)
	}
}

func TestServingWithoutAScanNeedsOpenSharing(t *testing.T) {
	t.Parallel()
	clamd := clamavtest.Start(t)
	in := start(t, byDefault, attestable, "PARCEL_CLAMAV_ADDR="+clamd.Addr)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	visitor := in.visitor()
	admin.setPolicy(object{
		"public_without_scan":   "allow",
		"hash_scan_attestation": object{"service": "cloudflare_csam", "statement": "Turned on for this zone."},
	})
	admin.exposed(true, false, "hash_scanner_missing", "attested")
	owner.publish()
	owner.put("a.txt", harmless)
	link := owner.publicURL("a.txt")
	in.report(link, "other")
	id := admin.onlyCase("")
	waits := func(state string) {
		t.Helper()
		if got := owner.state("a.txt"); got != state {
			t.Fatalf("the file is %s, want %s", got, state)
		}
		visitor.refused(503, "awaiting_scan", "GET", link, nil)
		if got := admin.want(200, "GET", moderated+"/cases/"+id, nil).str("reach.public_link"); got != "awaiting_scan" {
			t.Errorf("reach of a %s file = %s", state, got)
		}
		if r := admin.want(200, "POST", dryRun, admin.policyChange(object{"public_without_scan": "block"})); r.str("public_buckets.before") != "after_check" || r.str("public_buckets.after") != "after_check" {
			t.Errorf("dry run = %s", r.body)
		}
	}
	waits("pending")
	clamd.Down.Store(true)
	in.scan()
	waits("error")
	if r := admin.want(200, "POST", dryRun, admin.policyChange(object{"public_exposure": "allowed"})); r.str("public_buckets.after") != "open" || r.value("public_buckets.files_opening") != 1.0 {
		t.Errorf("dry run = %s", r.body)
	}
	admin.setPolicy(object{"public_exposure": "allowed"})
	visitor.want(200, "GET", link, nil)
	admin.setPolicy(object{"public_exposure": "requires_hash_scanner"})
	waits("error")
	clamd.Down.Store(false)
	in.scan()
	visitor.want(200, "GET", link, nil)
}
