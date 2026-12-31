package httpapi

import (
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/ratelimit"
)

const Prefix = apiPrefix

type Route struct {
	Method        string
	Path          string
	Public        bool
	Tenant        bool
	InstanceAdmin bool
	SessionOnly   bool
	RecentSignIn  time.Duration
	Throttled     bool
	Idempotent    bool
	TeamLead      bool
	Permissions   authz.Set
}

func (s *Server) Routes() []Route {
	out := make([]Route, len(s.routes))
	for i, r := range s.routes {
		out[i] = Route{
			Method: r.method, Path: r.path, Public: r.access.audience == everyone, Tenant: r.access.audience == members,
			InstanceAdmin: r.access.audience == administrators, SessionOnly: r.access.sessionOnly, RecentSignIn: r.access.recent,
			Throttled: r.throttled, Idempotent: r.idempotent, TeamLead: r.access.teamLead, Permissions: r.access.permissions,
		}
	}
	return out
}

func (s *Server) DeviceTries(id string, at time.Time) int { return tries(s.devices, id, at) }

func (s *Server) KnownDeviceTries(ip string, at time.Time) int { return tries(s.deviceIPs, ip, at) }

func tries(l *ratelimit.Limiter, key string, at time.Time) (allowed int) {
	for range 100 {
		if _, ok := l.Allow(key, at); !ok {
			break
		}
		allowed++
	}
	return allowed
}
