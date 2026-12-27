package httpapi_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan/clamav/clamavtest"
)

func (in *instance) report(link, category string) string {
	in.t.Helper()
	body := complaint(link)
	if body["category"] = category; category == "copyright" {
		body["contact"] = object{"name": "Ann", "email": "ann@example.test"}
		body["copyright"] = object{"work": "A song", "signature": "Ann Author", "authorized": true}
	}
	return in.visitor().want(202, "POST", "/abuse-reports", body).str("reference")
}

func TestReachSaysWhatIsServed(t *testing.T) {
	t.Parallel()
	clamd := clamavtest.Start(t)
	in := start(t, "PARCEL_CLAMAV_ADDR="+clamd.Addr)
	admin := in.firstAccount()
	open, closed := in.tenant("olive"), in.tenant("bob")
	open.publish()
	visitor := in.visitor()
	states := []string{"unscanned", "pending", "clean", "flagged", "quarantined", "error"}
	signed := map[string]string{}
	for _, tn := range []tenant{open, closed} {
		for _, state := range states {
			tn.put(state, harmless)
			signed[tn.org+state] = tn.presign(object{"key": state}).str("url")
			in.report(tn.publicURL(state), "other")
		}
	}
	reset := func() { in.exec(`UPDATE objects SET moderation_state = key`) }
	compare := func(situation string, tn tenant) {
		t.Helper()
		for _, state := range states {
			reset()
			reach := admin.want(200, "GET", moderated+"/cases?organization_id="+tn.org, nil)
			i := slices.Index(reach.items("data", "key"), state)
			detail := admin.want(200, "GET", moderated+"/cases/"+reach.str(fmt.Sprintf("data.%d.id", i)), nil)
			for path, serve := range map[string]func() response{
				"members":      func() response { return tn.send("GET", tn.at("/objects/content?key="+state), nil) },
				"public_link":  func() response { return visitor.send("GET", tn.publicURL(state), nil) },
				"signed_links": func() response { return visitor.send("GET", signed[tn.org+state], nil) },
			} {
				got := reach.str(fmt.Sprintf("data.%d.reach.%s", i, path))
				reset()
				status := serve().StatusCode
				want := map[int][]string{200: {"open", "unchecked"}, 503: {"awaiting_scan"}, 404: {"blocked", "none"}, 403: {"blocked", "none"}}[status]
				if !slices.Contains(want, got) || detail.str("reach."+path) != got {
					t.Errorf("%s: %s of a %s file says %s and answers %d", situation, path, state, got, status)
				}
				if (got == "unchecked") != (status == 200 && path != "members" && state != "clean") {
					t.Errorf("%s: %s of a %s file says %s", situation, path, state, got)
				}
				if (got == "none") != (path == "public_link" && tn.org == closed.org) {
					t.Errorf("%s: %s of a private bucket says %s", situation, path, got)
				}
			}
		}
	}
	for name, change := range map[string]object{
		"blocked until scanned": {"scan_public": true, "public_without_scan": "block"},
		"allowed without scan":  {"scan_public": true, "public_without_scan": "allow"},
		"not scanned":           {"scan_public": false, "public_without_scan": "block"},
		"not shared":            {"public_exposure": "disabled"},
	} {
		admin.setPolicy(object{"public_exposure": "allowed"})
		admin.setPolicy(change)
		compare(name, open)
		compare(name, closed)
	}
	admin.setPolicy(object{"public_exposure": "allowed"})
	id := admin.want(200, "GET", moderated+"/cases?organization_id="+open.org, nil).str("data.0.id")
	admin.act(id, object{"action": "suspend_owner"})
	compare("suspended", open)

	in.report(closed.publicURL("missing"), "phishing")
	if r := admin.want(200, "GET", moderated+"/cases?category=phishing", nil); r.value("data.0.reach") != nil {
		t.Errorf("a missing file has reach: %s", r.body)
	}
}

func TestCaseQueueStartsWithTheMostSevere(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	references := map[string]string{}
	for age, category := range []string{"other", "child_safety", "copyright", "malware", "illegal", "child_safety"} {
		key := fmt.Sprintf("%d-%s", age, category)
		references[key] = in.report(owner.publicURL(key), category)
		in.exec(`UPDATE moderation_cases SET opened_at = now() - make_interval(hours => $1) WHERE object_key = $2`, age, key)
	}
	keys := func(filter string) []string {
		t.Helper()
		var seen []string
		for cursor := ""; ; {
			page := admin.want(200, "GET", moderated+"/cases?limit=2"+filter+cursor, nil)
			seen = append(seen, page.items("data", "key")...)
			next, more := page.value("next_cursor").(string)
			if !more {
				return seen
			}
			cursor = "&cursor=" + url.QueryEscape(next)
		}
	}
	admin.act(admin.onlyCase("?reference="+references["1-child_safety"]), object{"action": "dismiss"})
	severe := []string{"5-child_safety", "1-child_safety", "4-illegal", "3-malware", "2-copyright", "0-other"}
	oldest := []string{"5-child_safety", "4-illegal", "3-malware", "2-copyright", "1-child_safety", "0-other"}
	newest := slices.Clone(oldest)
	slices.Reverse(newest)
	for filter, want := range map[string][]string{
		"":               severe,
		"&sort=severity": severe,
		"&sort=oldest":   oldest,
		"&sort=newest":   newest,
		"&status=open&category=child_safety&category=known_hash&category=illegal": {"5-child_safety", "4-illegal"},
		"&reference=" + references["3-malware"]:                                   {"3-malware"},
		"&legal_hold=false&status=dismissed":                                      {"1-child_safety"},
		"&legal_hold=true":                                                        nil,
	} {
		if got := keys(filter); !slices.Equal(got, want) {
			t.Errorf("cases%s = %v, want %v", filter, got, want)
		}
	}
	first := admin.want(200, "GET", moderated+"/cases?limit=3", nil)
	if got := first.items("data", "severity"); !slices.Equal(got, []string{"critical", "critical", "high"}) {
		t.Errorf("severities = %v", got)
	}
	if id := first.str("data.2.id"); admin.onlyCase("?reference="+id) != id {
		t.Error("a case is not found by its own id")
	}

	owner.put("held.txt", harmless)
	in.report(owner.publicURL("held.txt"), "other")
	admin.act(admin.want(200, "GET", moderated+"/cases?sort=newest", nil).str("data.0.id"), object{"action": "place_hold"})
	if got := keys("&legal_hold=true"); !slices.Equal(got, []string{"held.txt"}) {
		t.Errorf("held cases = %v", got)
	}
	for _, wrong := range []string{
		"category=child_safety&category=boring", "sort=status", "legal_hold=maybe", "reference=4f9c21d8",
		"sort=newest&cursor=" + url.QueryEscape(first.str("next_cursor")), "cursor=e30",
	} {
		admin.refused(422, "validation_failed", "GET", moderated+"/cases?"+wrong, nil)
	}
}

func TestAMoreSevereReportRaisesTheCase(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	link := in.tenant("olive").publicURL("a.txt")
	for _, step := range [][3]string{
		{"copyright", "copyright", "routine"}, {"other", "copyright", "routine"}, {"phishing", "phishing", "high"},
		{"malware", "phishing", "high"}, {"child_safety", "child_safety", "critical"}, {"illegal", "child_safety", "critical"},
	} {
		in.report(link, step[0])
		if r := admin.want(200, "GET", moderated+"/cases/"+admin.onlyCase(""), nil); r.str("category") != step[1] || r.str("severity") != step[2] {
			t.Errorf("after a report about %s the case is %s, %s", step[0], r.str("category"), r.str("severity"))
		}
	}
}

func TestRestrictedObjectsOfAProject(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	project := "/orgs/" + owner.org + "/projects/" + owner.project
	second := owner
	second.bucket = owner.want(201, "POST", project+"/buckets", object{"name": "more", "visibility": "public"}).str("id")
	elsewhere := owner
	elsewhere.project = owner.want(201, "POST", "/orgs/"+owner.org+"/projects", object{"name": "Other", "slug": "other"}).str("id")
	elsewhere.bucket = owner.want(201, "POST", "/orgs/"+owner.org+"/projects/"+elsewhere.project+"/buckets", object{"name": "other-files", "visibility": "public"}).str("id")
	owner.put("a.txt", harmless)
	owner.put("fine.txt", harmless)
	second.put("b.txt", harmless)
	second.put("c.txt", harmless)
	elsewhere.put("d.txt", harmless)
	in.exec(`UPDATE objects SET moderation_state = CASE key WHEN 'b.txt' THEN 'flagged' ELSE 'quarantined' END, moderation_notice = 'Because.' WHERE key <> 'fine.txt'`)

	viewer := owner.join("vera", "viewer")
	first := viewer.want(200, "GET", project+"/restricted-objects?limit=2", nil)
	rest := viewer.want(200, "GET", project+"/restricted-objects?limit=2&cursor="+url.QueryEscape(first.str("next_cursor")), nil)
	if first.str("data.0.object.key") != "c.txt" || first.str("data.1.object.key") != "b.txt" || rest.str("data.0.object.key") != "a.txt" || rest.value("next_cursor") != nil {
		t.Errorf("restricted objects = %s then %s", first.body, rest.body)
	}
	if first.str("data.1.bucket_id") != second.bucket || first.str("data.1.bucket_name") != "more" || first.str("data.1.object.moderation_state") != "flagged" ||
		first.str("data.1.object.moderation_notice") != "Because." || first.value("data.1.object.public_url") != nil {
		t.Errorf("restricted object = %s", first.body)
	}
}
