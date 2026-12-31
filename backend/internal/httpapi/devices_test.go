package httpapi_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

const wrongSecret = "wrong wrong wrong"

func (c *client) knowsDevice() *client {
	c.in.t.Helper()
	b := c.signsIn()
	b.want(204, "POST", "/auth/logout", nil)
	return b
}

func (c *client) device() string {
	c.in.t.Helper()
	return "Cookie: parcel_device=" + c.cookie("parcel_device")
}

type flood struct {
	target    *client
	addresses []*client
	checked   int
	began     time.Time
}

func (c *client) flooded() *flood {
	f := &flood{target: c, began: time.Now()}
	for range 30 {
		f.addresses = append(f.addresses, c.in.visitor())
	}
	return f
}

func (f *flood) guess() {
	t := f.target.in.t
	t.Helper()
	refused := 0
	for _, from := range f.addresses {
		switch r := from.send("POST", "/auth/login", object{"email": f.target.email, "password": wrongSecret}); r.StatusCode {
		case http.StatusUnauthorized:
			f.checked++
		case http.StatusTooManyRequests:
			refused++
		default:
			t.Fatalf("a wrong password = %d %s", r.StatusCode, r.body)
		}
	}
	if refused == 0 {
		t.Fatalf("%d addresses did not reach the limit of the account", len(f.addresses))
	}
}

func (f *flood) refuses(password string, headers ...string) {
	in := f.target.in
	in.t.Helper()
	var r response
	for range 3 {
		f.guess()
		if r = in.visitor().send("POST", "/auth/login", object{"email": " " + strings.ToUpper(f.target.email), "password": password}, headers...); r.StatusCode == http.StatusTooManyRequests {
			break
		}
	}
	r.is(429, "rate_limited")
}

func TestGuessesFromManyAddressesDoNotKeepAKnownDeviceOut(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	mira := in.register("mira", nil)
	laptop := mira.knowsDevice()
	attack := mira.flooded()
	for range 8 {
		attack.guess()
		laptop.want(200, "POST", "/auth/login", mira.credentials())
		laptop.want(200, "POST", "/auth/login", mira.credentials())
	}
	laptop.want(204, "POST", "/auth/logout", nil)
	attack.guess()
	laptop.want(200, "POST", "/auth/login", mira.credentials())
	if most := 11 + int(time.Since(attack.began)/(6*time.Second)); attack.checked > most {
		t.Errorf("%d wrong passwords from many addresses were checked, want at most %d", attack.checked, most)
	}
	mira.flooded().refuses(secret)
}

func TestADeviceIsKnownForItsAccountOnly(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	mira, zoe := in.register("mira", nil), in.register("zoe", nil)
	laptop := mira.knowsDevice()
	_, signed, _ := strings.Cut(laptop.device(), ".")
	for name, cookie := range map[string]string{
		"another account": zoe.device(), "no signature": "Cookie: parcel_device=x", "another device": "Cookie: parcel_device=x." + signed,
	} {
		t.Log(name)
		mira.flooded().refuses(secret, cookie)
	}
	laptop.want(200, "POST", "/auth/login", object{"email": " Mira@Example.test ", "password": secret})
}

func TestACopiedDeviceCookieIsLockedAlone(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	mira, zoe := in.register("mira", nil), in.register("zoe", nil)
	tablet := zoe.knowsDevice()
	for range 10 {
		in.visitor().refused(401, "invalid_credentials", "POST", "/auth/login", object{"email": zoe.email, "password": wrongSecret}, tablet.device())
	}
	tablet.want(200, "POST", "/auth/login", zoe.credentials())

	laptop, phone := mira.knowsDevice(), mira.knowsDevice()
	mira.flooded().guess()
	began, checked := time.Now(), 0
	for range 40 {
		if in.visitor().send("POST", "/auth/login", object{"email": mira.email, "password": wrongSecret}, laptop.device()).StatusCode == http.StatusUnauthorized {
			checked++
		}
	}
	if most := 11 + int(time.Since(began)/(6*time.Second)); checked < 10 || checked > most {
		t.Errorf("a copied cookie had %d wrong passwords checked, want 10 to %d", checked, most)
	}
	mira.flooded().refuses(secret, laptop.device())
	phone.want(200, "POST", "/auth/login", mira.credentials())

	copied, _ := in.app.API.Signer.VerifyDevice(laptop.cookie("parcel_device"), mira.email, time.Now())
	for _, later := range []struct {
		after time.Duration
		tries int
	}{{0, 0}, {5 * time.Minute, 0}, {2 * time.Hour, 10}} {
		if tries := in.app.API.DeviceTries(copied.ID, began.Add(later.after)); tries != later.tries {
			t.Errorf("a used-up cookie has %d tries after %s, want %d", tries, later.after, later.tries)
		}
	}
}

func TestAKnownDeviceDoesNotShareTheLimitOfItsAddress(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t, "PARCEL_PUBLIC_URL="+localOrigin)
	mira, zoe := in.register("mira", nil), in.register("zoe", nil)
	laptop, phone, tablet, neighbour := mira.knowsDevice(), mira.knowsDevice(), zoe.knowsDevice(), in.visitor()
	passkey := zoe.addsPasskey()
	phone.wantStep("connect", idp.as("subject-mira", "mira@provider.test", true).signIn(phone))
	laptop.ip, phone.ip, tablet.ip = neighbour.ip, neighbour.ip, neighbour.ip
	usesUpTheAddress := func() {
		t.Helper()
		neighbour.limited("/auth/login", object{"email": "ghost@example.test", "password": wrongSecret})
	}
	usesUpTheAddress()
	laptop.want(200, "POST", "/auth/login", mira.credentials())
	usesUpTheAddress()
	phone.want(200, "POST", "/auth/attempt/connect", mira.credentials())
	usesUpTheAddress()
	tablet.refused(401, "second_step_required", "POST", "/auth/login", zoe.credentials())
	passkey.signs(tablet, tablet.challenge("/auth/attempt/passkey")).is(200, "")
	tablet.refused(401, "second_step_required", "POST", "/auth/login", zoe.credentials())
	usesUpTheAddress()
	tablet.want(200, "POST", "/auth/attempt/code", with("recovery_code", passkey.codes[0]))
	usesUpTheAddress()
}

func TestOneAddressCannotTryManyAccounts(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	guesser, tried := in.visitor(), 0
	for ; tried < 30; tried++ {
		if guesser.send("POST", "/auth/login", object{"email": fmt.Sprintf("person-%d@example.test", tried), "password": wrongSecret}).StatusCode == http.StatusTooManyRequests {
			break
		}
	}
	if tried < 10 || tried == 30 {
		t.Errorf("one address was limited after %d accounts", tried)
	}
}

func TestKnownDevicesOfOneAddressAreLimitedTogether(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	mira := in.register("mira", nil)
	laptop, neighbour := mira.knowsDevice(), in.visitor()
	laptop.ip = neighbour.ip
	usesUpTheAddress := func() {
		t.Helper()
		neighbour.limited("/auth/login", object{"email": "ghost@example.test", "password": wrongSecret})
	}
	usesUpTheAddress()
	laptop.want(200, "POST", "/auth/login", mira.credentials())

	later := time.Now().Add(time.Hour)
	if tries := in.app.API.KnownDeviceTries(laptop.ip, later); tries != 60 {
		t.Errorf("known devices have %d tries at one address, want 60", tries)
	}
	if tries := in.app.API.KnownDeviceTries(laptop.ip, later.Add(30*time.Second)); tries != 30 {
		t.Errorf("known devices have %d new tries after 30 seconds, want 30", tries)
	}
	var r response
	for range 3 {
		usesUpTheAddress()
		if r = laptop.send("POST", "/auth/login", mira.credentials()); r.StatusCode == http.StatusTooManyRequests {
			break
		}
	}
	r.is(429, "rate_limited")
	laptop.ip = in.visitor().ip
	laptop.want(200, "POST", "/auth/login", mira.credentials())
}

func TestSigningInAgainAndAgainIsLimitedOnAKnownDevice(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	laptop := in.register("mira", nil).knowsDevice()
	for range 90 {
		if laptop.send("POST", "/auth/login", laptop.credentials()).StatusCode == http.StatusTooManyRequests {
			return
		}
	}
	t.Error("a known device signs in without a limit")
}

func TestEverySignInMakesTheDeviceKnown(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t, "PARCEL_PUBLIC_URL="+localOrigin)
	for _, way := range waysIn(in, idp) {
		b := way.owner.browser()
		finish := way.begin(b, false)
		if b.cookie("parcel_device") != "" {
			t.Errorf("%s: the device is known before the sign-in is complete", way.name)
		}
		if r := finish(); r.StatusCode >= 400 {
			t.Fatalf("%s = %d %s", way.name, r.StatusCode, r.body)
		}
		device, ok := in.app.API.Signer.VerifyDevice(b.cookie("parcel_device"), way.owner.email, time.Now())
		if left := time.Until(device.ExpiresAt); !ok || left > 365*24*time.Hour || left < 364*24*time.Hour {
			t.Errorf("%s: device = %+v, %v", way.name, device, ok)
		}
		if strings.Contains(in.logs.String(), device.ID) {
			t.Errorf("%s: the device cookie is in the log", way.name)
		}
	}
	alone := idp.registers("alone")
	if alone.cookie("parcel_device") != "" {
		t.Error("an account without a password has a device cookie")
	}
	alone.want(204, "POST", "/me/password", object{"new_password": secret})
	attack := alone.flooded()
	attack.guess()
	alone.want(200, "POST", "/auth/login", alone.credentials())
}

func TestANewPasswordForgetsOtherDevices(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	mira := in.register("mira", nil)
	laptop, phone := mira.signsIn(), mira.knowsDevice()
	laptop.want(204, "POST", "/me/password", object{"current_password": secret, "new_password": newSecret})
	attack := mira.flooded()
	attack.refuses(newSecret, phone.device())
	laptop.want(200, "POST", "/auth/login", object{"email": mira.email, "password": newSecret})

	recovered, token := in.visitor(), admin.recovers(mira)
	recovered.want(204, "POST", useRecovery, recovering(token, secret))
	recovered.refused(401, "unauthenticated", "GET", "/me", nil)
	attack.refuses(secret, laptop.device())
	recovered.want(200, "POST", "/auth/login", mira.credentials())
}

func TestEndingSessionsKeepsDevicesKnown(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	mira := in.register("mira", nil)
	laptop, thief := mira.signsIn(), mira.signsIn()
	attack := mira.flooded()
	thief.want(200, "DELETE", mySessions, nil)
	laptop.refused(401, "unauthenticated", "GET", "/me", nil)
	attack.guess()
	laptop.want(200, "POST", "/auth/login", ending(mira.credentials()))
	thief.refused(401, "unauthenticated", "GET", "/me", nil)

	if r := admin.want(200, "DELETE", "/admin/accounts/"+mira.userID+"/sessions", nil); r.value("ended_sessions") != 1.0 {
		t.Errorf("ended = %s", r.body)
	}
	laptop.refused(401, "unauthenticated", "GET", "/me", nil)
	in.visitor().refused(401, "unauthenticated", "GET", "/me", nil, laptop.device())
	attack.guess()
	laptop.want(200, "POST", "/auth/login", mira.credentials())
}
