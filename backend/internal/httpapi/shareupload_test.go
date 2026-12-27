package httpapi_test

import (
	"context"
	"io"
	"strings"
	"sync"
	"testing"
)

const waitToSend = "Expect: 100-continue"

type meanwhile struct {
	happens func()
	io.Reader
}

func (m *meanwhile) Read(p []byte) (int, error) {
	if m.happens != nil {
		m.happens()
		m.happens = nil
	}
	return m.Reader.Read(p)
}

func (tn tenant) keepsNothing(created int) {
	t := tn.in.t
	t.Helper()
	tn.in.sweep()
	files, stored := tn.in.count(`SELECT count(*) FROM objects WHERE bucket_id = $1`, tn.bucket), tn.in.storedFiles()
	used := tn.in.count(`SELECT used_bytes + object_count FROM buckets WHERE id = $1`, tn.bucket)
	if files != 0 || stored != 0 || used != 0 {
		t.Errorf("a refused upload left %d files, %d on the disk and %d in the usage", files, stored, used)
	}
	for _, action := range []string{"object.upload", "object.delete"} {
		if n := tn.in.count(`SELECT count(*) FROM audit_events WHERE organization_id = $1 AND action = $2`, tn.org, action); n != created {
			t.Errorf("%d entries %s in the audit log, want %d", n, action, created)
		}
	}
}

func TestAnUploadWithoutItsLinkIsNotKept(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	tighten := func(owner tenant) func() {
		return func() {
			if r := owner.send("PATCH", owner.settings(true), object{"require_password": true}); r.StatusCode != 200 {
				t.Errorf("settings = %d %s", r.StatusCode, r.body)
			}
		}
	}

	early := in.tenant("olive")
	body, contentType := form(t, "file", "a.txt", "text/plain", harmless)
	early.refused(422, outsidePolicy, "POST", early.at("/shares"), &meanwhile{tighten(early), strings.NewReader(string(body))}, contentType, waitToSend).refuses("password")
	early.keepsNothing(0)

	late := in.tenant("carl")
	late.refused(422, outsidePolicy, "POST", late.at("/shares"), &meanwhile{tighten(late), strings.NewReader(harmless)}, waitToSend).refuses("password")
	late.keepsNothing(1)

	closed := in.tenant("dora")
	closing := func() { admin.setPolicy(object{"public_exposure": "disabled"}) }
	closed.refused(403, "public_exposure_blocked", "POST", closed.at("/shares"), &meanwhile{closing, strings.NewReader(harmless)}, waitToSend)
	closed.keepsNothing(1)
}

const noNewLinks = `LOCK TABLE share_links IN EXCLUSIVE MODE`

func TestWithdrawingAnUploadSparesWhatReplacedIt(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("b.txt", "of a colleague")
	in.whileLocked(noNewLinks, nil, func() {
		if r := owner.send("POST", owner.at("/shares?naming=original&filename=a.txt"), harmless); r.StatusCode != 404 {
			t.Errorf("upload = %d %s", r.StatusCode, r.body)
		}
	}, `WITH gone AS (DELETE FROM objects WHERE bucket_id = $1 AND key = 'a.txt' RETURNING id)
		UPDATE objects SET key = 'a.txt' WHERE bucket_id = $1 AND key = 'b.txt' AND EXISTS (SELECT 1 FROM gone)`, owner.bucket)
	if got := owner.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil); string(got.body) != "of a colleague" {
		t.Errorf("the file that took the name = %q", got.body)
	}
}

func TestAnUploadIsWithdrawnWhenTheClientLeaves(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	tx, err := in.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) }()
	if _, err := tx.Exec(t.Context(), noNewLinks); err != nil {
		t.Fatal(err)
	}
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	var group sync.WaitGroup
	group.Go(func() {
		res, err := owner.http.Do(owner.request("POST", owner.at("/shares"), strings.NewReader(harmless)).WithContext(ctx))
		if err == nil {
			_ = res.Body.Close()
			t.Errorf("a client that left got an answer: %d", res.StatusCode)
		}
	})
	in.untilBlocked("INSERT INTO share_links")
	leave()
	in.untilBlocked("DELETE FROM objects")
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	group.Wait()
	in.exec(`SELECT 1 FROM buckets WHERE id = $1 FOR UPDATE`, owner.bucket)
	owner.keepsNothing(1)
}
