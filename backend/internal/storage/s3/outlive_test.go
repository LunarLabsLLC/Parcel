package s3

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestARequestOutlivesItsSenderByTenMinutes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sender, leave := context.WithCancel(t.Context())
		ctx, stop := outlive(sender)
		defer stop()
		time.Sleep(time.Hour)
		leave()
		time.Sleep(10*time.Minute - time.Second)
		if ctx.Err() != nil {
			t.Error("the request ended with its sender")
		}
		time.Sleep(2 * time.Second)
		if ctx.Err() == nil {
			t.Error("the request goes on for ever")
		}
	})
}
