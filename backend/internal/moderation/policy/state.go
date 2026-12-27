package policy

import (
	"net/http"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

type State string

const (
	Unscanned   State = "unscanned"
	Pending     State = "pending"
	Clean       State = "clean"
	Flagged     State = "flagged"
	Quarantined State = "quarantined"
	Failed      State = "error"
)

var States = []State{Unscanned, Pending, Clean, Flagged, Quarantined, Failed}

type Audience int

const (
	PublicLink Audience = iota
	SignedLink
	Preview
	Members
)

type Access string

const (
	Open       Access = "open"
	Unchecked  Access = "unchecked"
	AwaitsScan Access = "awaiting_scan"
	Closed     Access = "blocked"
	NoLink     Access = "none"
)

func (p Policy) passed(state State, hashChecked bool) bool {
	return state == Clean && (hashChecked || !p.Exposure.hashesRequired)
}

func (p Policy) NeedsScan(state State, hashChecked bool) bool {
	return p.ScanPublic && (state == Unscanned || state == Clean && !p.passed(state, hashChecked))
}

func (p Policy) Access(state State, hashChecked bool, audience Audience) Access {
	switch {
	case state == Quarantined, state == Flagged && audience == Preview, !p.Exposure.Serves(audience):
		return Closed
	case audience == Members, audience == Preview, p.passed(state, hashChecked):
		return Open
	case !state.Linkable():
		return Closed
	case !p.ScanPublic, p.PublicExposure == Allowed && p.PublicWithoutScan == Allow:
		return Unchecked
	}
	return AwaitsScan
}

func (s State) Linkable() bool {
	return s != Quarantined && s != Flagged
}

func Blocked() *problem.Error {
	return problem.Forbidden("object_quarantined", "The operator of this instance has blocked this file.")
}

func UnderReview() *problem.Error {
	return problem.Conflict("object_under_review", "The operator of this instance has to review this file before it can be shared.")
}

func AwaitingScan() *problem.Error {
	return problem.New(http.StatusServiceUnavailable, "awaiting_scan", "This file is still being checked. Try again shortly.")
}
