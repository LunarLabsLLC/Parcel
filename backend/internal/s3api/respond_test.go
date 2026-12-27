package s3api

import (
	"encoding/xml"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/fault"
)

func TestSlowWorkKeepsTheConnectionOpen(t *testing.T) {
	keepAlive = 5 * time.Millisecond
	defer func() { keepAlive = 10 * time.Second }()
	type done struct {
		XMLName xml.Name `xml:"Done"`
	}
	for name, tc := range map[string]struct {
		slow   bool
		err    error
		status int
		want   string
	}{
		"fast":         {false, nil, 200, "<Done></Done>"},
		"slow":         {true, nil, 200, "<Done></Done>"},
		"fast failure": {false, fault.Denied("No."), 403, "<Code>AccessDenied</Code>"},
		"slow failure": {true, fault.Denied("No."), 200, "<Code>AccessDenied</Code>"},
		"slow crash":   {true, errors.New("disk path /secret"), 200, "<Code>InternalError</Code>"},
	} {
		w := httptest.NewRecorder()
		c := &call{
			Request: &transport.Request{Request: httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil), W: w},
			api:     &API{Log: slog.New(slog.DiscardHandler)}, op: &operation{},
		}
		if err := c.replyWhenDone(func() (any, error) {
			if tc.slow {
				time.Sleep(60 * time.Millisecond)
			}
			return done{}, tc.err
		}); err != nil {
			c.fail(err)
		}
		body := w.Body.String()
		if w.Code != tc.status || !strings.HasPrefix(body, xml.Header) || !strings.Contains(body, tc.want) || strings.Contains(body, "/secret") {
			t.Errorf("%s = %d %q", name, w.Code, body)
		}
		if waited := strings.Contains(body, "\n  "); waited != tc.slow {
			t.Errorf("%s: kept alive = %t: %q", name, waited, body)
		}
	}
}
