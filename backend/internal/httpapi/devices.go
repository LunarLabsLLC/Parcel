package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/ratelimit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/token"
	"github.com/LunarLabsLLC/Parcel/backend/internal/signing"
)

const (
	deviceCookie   = "parcel_device"
	deviceLifetime = 365 * 24 * time.Hour
)

func (s *Server) rememberDevice(w http.ResponseWriter, user identity.User) {
	if user.PasswordChangedAt == nil {
		return
	}
	device := signing.Device{ID: token.New(), Email: user.Email, PasswordSetAt: *user.PasswordChangedAt, ExpiresAt: time.Now().Add(deviceLifetime)}
	s.setCookie(w, deviceCookie, s.Signer.DeviceToken(device), device.ExpiresAt)
}

func (s *Server) limitPassword(rq *transport.Request, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	known, err := s.fromKnownDevice(rq.Request, email)
	if known || err != nil {
		return err
	}
	if err := s.limitAddress(rq.W, rq.Request); err != nil {
		return err
	}
	if wait, ok := s.credentials.Allow("account:"+email, time.Now()); !ok {
		return tooManyRequests(rq.W, wait)
	}
	return nil
}

func (s *Server) fromKnownDevice(r *http.Request, email string) (bool, error) {
	now := time.Now()
	device, signed := s.Signer.VerifyDevice(s.cookieValue(r, deviceCookie), email, now)
	if !signed {
		return false, nil
	}
	current, err := s.Accounts.HasPasswordFrom(r.Context(), email, device.PasswordSetAt)
	if err != nil || !current {
		return false, err
	}
	if _, ok := s.devices.Allow(device.ID, now); !ok {
		return false, nil
	}
	if _, ok := s.deviceIPs.Allow(clientKey(r), now); !ok {
		return false, nil
	}
	_, ok := s.allDevices.Allow(email, now)
	return ok, nil
}

func (s *Server) limitAddress(w http.ResponseWriter, r *http.Request) error {
	if wait, ok := s.credentials.Allow("ip:"+clientKey(r), time.Now()); !ok {
		return tooManyRequests(w, wait)
	}
	return nil
}

func clientKey(r *http.Request) string {
	return ratelimit.ClientKey(reqctx.From(r.Context()).ClientIP)
}

func (s *Server) limitAttempt(next transport.Handler) transport.Handler {
	return func(rq *transport.Request) error {
		attempt := s.cookieValue(rq.Request, attemptCookie)
		if attempt == "" {
			if err := s.limitAddress(rq.W, rq.Request); err != nil {
				return err
			}
		} else if wait, ok := s.attempts.Allow(attempt, time.Now()); !ok {
			return tooManyRequests(rq.W, wait)
		}
		return next(rq)
	}
}
