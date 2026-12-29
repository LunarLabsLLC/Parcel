package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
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
	for busy, block := range map[string]func(*instance) (release func()){
		"every connection":      (*instance).takesEveryConnection,
		"the row of the upload": func(in *instance) func() { return in.holds(`multipart_uploads`) },
	} {
		t.Run(busy, func(t *testing.T) {
			t.Parallel()
			in, parts := withEvents(t)
			in.app.API.Objects.Pace.Renewal = 9 * time.Second
			owner := in.tenant("olive")
			upload := owner.begin("a")
			list := object{"parts": []object{owner.part(upload, 1, []byte("kept"))}}
			parts.completing = func(complete func() error) error {
				lease := in.text(`SELECT completing_until[1]::text FROM multipart_uploads`)
				release := block(in)
				time.Sleep(14500 * time.Millisecond)
				release()
				free := time.Now()
				in.eventually("the lease is renewed", func() bool {
					return in.count(`SELECT count(*) FROM multipart_uploads WHERE completing_until[1] > $1::timestamptz`, lease) == 1
				})
				if late := time.Since(free); late > 2*time.Second {
					t.Errorf("the lease was renewed %v after the database was free", late)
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

func (c completion) sendUnanswered(ctx context.Context) {
	c.t.Helper()
	body := bytes.NewReader(must[[]byte](c.t)(json.Marshal(c.list)))
	if res, err := c.owner.http.Do(c.owner.request("POST", c.upload+"/complete", body, "Content-Type: application/json").WithContext(ctx)); err == nil {
		res.Body.Close()
	}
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
