package enrollment_test

import (
	"errors"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan/enrollment"
)

func TestProvidersNeverReportAResult(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"photodna", "cloudflare_csam"} {
		provider, found := enrollment.Find(name)
		if !found {
			t.Fatalf("%s is missing", name)
		}
		if match, err := provider.Scan(t.Context(), nil); match != nil || !errors.Is(err, enrollment.ErrRequired) {
			t.Errorf("%s scan = %v, %v", name, match, err)
		}
	}
	if _, found := enrollment.Find("none"); found {
		t.Error("none is not a provider")
	}
}
