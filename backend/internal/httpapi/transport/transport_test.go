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
	body := &idleReader{source: iotest.ErrReader(os.ErrDeadlineExceeded), controller: http.NewResponseController(httptest.NewRecorder())}
	_, err := body.Read(make([]byte, 1))
	if refusal, ok := errors.AsType[*problem.Error](err); !ok || refusal.Status != http.StatusRequestTimeout || refusal.Code != "upload_timeout" {
		t.Errorf("error = %v", err)
	}
}
