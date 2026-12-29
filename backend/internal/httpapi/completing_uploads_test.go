package httpapi_test

import (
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
