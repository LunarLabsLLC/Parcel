package httpapi

import "github.com/LunarLabsLLC/Parcel/backend/internal/authz"

const Prefix = apiPrefix

type Route struct {
	Method        string
	Path          string
	Public        bool
	Tenant        bool
	InstanceAdmin bool
	SessionOnly   bool
	RecentSignIn  bool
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
