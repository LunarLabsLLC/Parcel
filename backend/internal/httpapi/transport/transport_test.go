package transport

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"testing/iotest"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

func TestASenderWhoGoesSilentGetsATimeout(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	body := &idleReader{source: iotest.ErrReader(os.ErrDeadlineExceeded), w: w, controller: http.NewResponseController(w)}
	_, err := body.Read(make([]byte, 1))
	if refusal, ok := errors.AsType[*problem.Error](err); !ok || refusal.Status != http.StatusRequestTimeout || refusal.Code != "upload_timeout" {
		t.Errorf("error = %v", err)
	}
	if w.Header().Get("Connection") != "close" {
		t.Error("the answer waits for the rest of the body")
	}
}
