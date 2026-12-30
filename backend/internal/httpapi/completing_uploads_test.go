package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

func (in *instance) takesEveryConnection() (release func()) {
	in.t.Helper()
	var taken []*pgxpool.Conn
	for range in.pool.Config().MaxConns {
		taken = append(taken, must[*pgxpool.Conn](in.t)(in.pool.Acquire(in.t.Context())))
	}
	return func() {
		for _, conn := range taken {
			conn.Release()
		}
	}
}

func TestALeaseIsRenewedAsSoonAsTheDatabaseAnswers(t *testing.T) {
	t.Parallel()
	for busy, database := range map[string]struct {
		block   func(*instance) (release func())
		givesUp bool
	}{
		"every connection":      {block: (*instance).takesEveryConnection},
		"the row of the upload": {block: func(in *instance) func() { return in.holds(`multipart_uploads`) }, givesUp: true},
	} {
		t.Run(busy, func(t *testing.T) {
			t.Parallel()
			in, parts := withEvents(t)
			in.app.API.Objects.Pace.Renewal = 9 * time.Second
			owner := in.tenant("olive")
			upload := owner.begin("a")
			list := object{"parts": []object{owner.part(upload, 1, []byte("kept"))}}
			parts.completing = func(complete func() error) error {
				lease := func() string { return in.text(`SELECT completing_until[1]::text FROM multipart_uploads`) }
				before := lease()
				release := database.block(in)
				time.Sleep(14500 * time.Millisecond)
				release()
				free := time.Now()
				in.eventually("the lease is renewed", func() bool { return lease() != before })
				if late := time.Since(free); late > 2*time.Second {
					t.Errorf("the lease was renewed %v after the database was free", late)
				}
				if gaveUp := strings.Contains(in.logs.String(), "could not be renewed"); gaveUp != database.givesUp {
					t.Errorf("a renewal gave up: %v", gaveUp)
				}
				renewed := lease()
				time.Sleep(1500 * time.Millisecond)
				if lease() != renewed {
					t.Error("the next renewal did not wait for its time")
				}
				return complete()
			}
			owner.want(200, "POST", upload+"/complete", list)
			in.addsUp()
		})
	}
}

type completion struct {
	*instance
	parts  *eventfulParts
	owner  tenant
	upload string
	list   object
}

func completing(t *testing.T) completion {
	t.Helper()
	in, parts := withEvents(t)
	in.hurry(time.Hour, 1)
	owner := in.tenant("olive")
	upload := owner.begin("a")
	return completion{in, parts, owner, upload, object{"parts": []object{owner.part(upload, 1, []byte("kept"))}}}
}

func (tn tenant) sendUnanswered(ctx context.Context, method, target string, body []byte) {
	tn.in.t.Helper()
	if res, err := tn.http.Do(tn.request(method, target, bytes.NewReader(body), "Content-Type: application/json").WithContext(ctx)); err == nil {
		res.Body.Close()
	}
}

func (c completion) sendUnanswered(ctx context.Context) {
	c.t.Helper()
	c.owner.sendUnanswered(ctx, "POST", c.upload+"/complete", must[[]byte](c.t)(json.Marshal(c.list)))
}

func (c completion) renews(leases int) {
	c.t.Helper()
	for range 2 {
		before := c.text(`SELECT max(u)::text FROM multipart_uploads, unnest(completing_until) u`)
		c.eventually(fmt.Sprintf("%d leases are renewed", leases), func() bool {
			return c.count(`SELECT count(*) FROM multipart_uploads WHERE cardinality(completing_until) = $1 AND $2::timestamptz < ALL (completing_until)`, leases, before) == 1
		})
	}
}

func (c completion) renewsNothing() {
	c.t.Helper()
	pause := 3 * c.app.API.Objects.Pace.Renewal
	time.Sleep(pause)
	before := c.pool.Stat().AcquireCount()
	time.Sleep(pause)
	if asked := c.pool.Stat().AcquireCount() - before; asked != 0 {
		c.t.Errorf("the database was asked %d times after the last renewal", asked)
	}
}

func TestAPanicOfTheStorageEndsTheRenewing(t *testing.T) {
	t.Parallel()
	c := completing(t)
	c.parts.completing = func(func() error) error {
		c.renews(1)
		panic("the storage driver")
	}
	c.sendUnanswered(t.Context())
	c.renewsNothing()
}

func TestEachCompletionRenewsItsOwnLease(t *testing.T) {
	t.Parallel()
	c := completing(t)
	reached, ended, second := make(chan struct{}), make(chan struct{}), make(chan response, 1)
	end := sync.OnceFunc(func() { close(ended) })
	t.Cleanup(end)
	complete := func() response { return c.owner.send("POST", c.upload+"/complete", c.list) }
	c.parts.completing = func(assemble func() error) error {
		c.parts.completing = func(func() error) error {
			close(reached)
			<-ended
			return storage.ErrInvalidUpload
		}
		go func() { second <- complete() }()
		<-reached
		c.renews(2)
		end()
		if r := <-second; r.StatusCode != 409 || r.str("code") != "parts_changed" {
			t.Errorf("the second completion = %d %s", r.StatusCode, r.body)
		}
		c.renews(1)
		return assemble()
	}
	if r := complete(); r.StatusCode != 200 {
		t.Errorf("the first completion = %d %s", r.StatusCode, r.body)
	}
}

func TestARefusedCompletionWaitsForItsLastRenewal(t *testing.T) {
	t.Parallel()
	c := completing(t)
	c.parts.completing = func(func() error) error {
		release := c.holds(`multipart_uploads`)
		c.wantWaiting(1)
		time.AfterFunc(time.Second/2, release)
		return storage.ErrInvalidUpload
	}
	c.owner.refused(409, "parts_changed", "POST", c.upload+"/complete", c.list)
	c.owner.part(c.upload, 1, []byte("accepted at once"))
}

func TestRenewingEndsWithTheUpload(t *testing.T) {
	t.Parallel()
	c := completing(t)
	c.parts.completing = func(func() error) error {
		c.renews(1)
		c.owner.want(204, "DELETE", c.upload, nil)
		c.renewsNothing()
		return storage.ErrInvalidUpload
	}
	c.owner.refused(409, "parts_changed", "POST", c.upload+"/complete", c.list)
}

func TestRenewingGoesOnWhenTheSenderLeaves(t *testing.T) {
	t.Parallel()
	c := completing(t)
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	ended := make(chan struct{})
	c.parts.completing = func(assemble func() error) error {
		defer close(ended)
		leave()
		time.Sleep(c.app.API.Objects.Pace.Renewal)
		c.renews(1)
		return assemble()
	}
	c.sendUnanswered(ctx)
	<-ended
}

func TestAFileIsKeptWhenTheCheckOfItsUploadFails(t *testing.T) {
	t.Parallel()
	c := completing(t)
	key := c.text(`SELECT storage_key FROM multipart_uploads`)
	c.parts.completing = func(assemble func() error) error {
		if err := assemble(); err != nil {
			return err
		}
		c.exec(`ALTER TABLE multipart_uploads RENAME TO out_of_reach`)
		return errAnswerLost
	}
	c.owner.refused(500, "internal_error", "POST", c.upload+"/complete", c.list)
	c.exec(`ALTER TABLE out_of_reach RENAME TO multipart_uploads`)
	if told := c.logs.String(); !strings.Contains(told, `"upload_id":"`+path.Base(c.upload)+`","storage_key":"`+key+`"`) {
		t.Error("the log does not name the upload and the file that may be left")
	}
	c.owner.want(200, "POST", c.upload+"/complete", c.list)
	if content := c.owner.want(200, "GET", c.owner.file("a"), nil).body; string(content) != "kept" {
		t.Errorf("the saved file is %q", content)
	}
	c.addsUp()
}

func TestAPartOfASenderWhoLeftIsDeletedOnceTheDatabaseAnswers(t *testing.T) {
	t.Parallel()
	in, parts := withEvents(t)
	owner := in.tenant("olive")
	upload := owner.begin("a")
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	parts.stored = func() error {
		release := in.takesEveryConnection()
		leave()
		time.Sleep(time.Second / 4)
		time.AfterFunc(6*time.Second, release)
		return nil
	}
	owner.sendUnanswered(ctx, "PUT", upload+"/parts/1", []byte("left"))
	time.Sleep(6 * time.Second)
	in.eventually("the part gives its room back", func() bool { return in.count(`SELECT count(*) FROM upload_reservations`) == 0 })
	if on := in.storedBytes(); on != 0 || owner.reserved() != 0 {
		t.Errorf("%d bytes on the disk, %v reserved", on, owner.reserved())
	}
	in.addsUp()
}
