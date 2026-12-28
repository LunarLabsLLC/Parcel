package twostep

import (
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
)

func TestCodesOfOnePeriodBeforeAndAfter(t *testing.T) {
	const key = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
	start := time.Unix(1_800_000_000, 0)
	for _, now := range []time.Time{start, start.Add(15 * time.Second), start.Add(29 * time.Second)} {
		for shift, want := range map[time.Duration]bool{
			-90 * time.Second: false, -60 * time.Second: false, -30 * time.Second: true, 0: true,
			30 * time.Second: true, 60 * time.Second: false, 90 * time.Second: false,
		} {
			at := now.Add(shift)
			code, err := totp.GenerateCode(key, at)
			if err != nil {
				t.Fatal(err)
			}
			step, right := match(key, code, 0, now)
			if right != want || want && step != at.Unix()/secondsInPeriod {
				t.Errorf("a code of %v, entered %v after the period began = %v at %d", shift, now.Sub(start), right, step)
			}
		}
	}
}
