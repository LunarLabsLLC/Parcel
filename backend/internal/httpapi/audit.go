package httpapi

import (
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

const longestAuditTerm = 64

func (s *Server) listAuditEvents(rq *transport.Request) error {
	filter, page, err := auditSearch(rq)
	if err != nil {
		return err
	}
	list, err := audit.List(rq.Context(), s.Pool, rq.Grant.OrgID, filter, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) listInstanceAuditEvents(rq *transport.Request) error {
	filter, page, err := auditSearch(rq)
	if err != nil {
		return err
	}
	if filter.ProjectID != "" {
		return problem.InvalidField("project_id", "cannot be used here, because no event of the instance has a project")
	}
	list, err := audit.ReadInstance(rq.Context(), s.Pool, filter, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) getAuditSettings(rq *transport.Request) error {
	current, err := audit.CurrentSettings(rq.Context(), s.Pool)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, current)
}

func (s *Server) setAuditSettings(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		RetentionDays int `json:"retention_days"`
	}](rq)
	if err != nil {
		return err
	}
	current, err := audit.Change(rq.Context(), s.Pool, in.RetentionDays)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, current)
}

func auditSearch(rq *transport.Request) (audit.Filter, paging.Page, error) {
	page, err := rq.Page()
	if err != nil {
		return audit.Filter{}, page, err
	}
	q := rq.URL.Query()
	filter := audit.Filter{
		Action: q.Get("action"), ActionPrefix: q.Get("action_prefix"), ActorID: q.Get("actor_id"), ProjectID: q.Get("project_id"),
		ResourceType: q.Get("resource_type"), ResourceID: q.Get("resource_id"),
	}
	for name, term := range map[string]string{"action": filter.Action, "action_prefix": filter.ActionPrefix, "resource_type": filter.ResourceType} {
		if len(term) > longestAuditTerm || !utf8.ValidString(term) || strings.Contains(term, "\x00") {
			return filter, page, problem.InvalidField(name, "is too long or has characters that no event has")
		}
	}
	for name, id := range map[string]string{"actor_id": filter.ActorID, "project_id": filter.ProjectID, "resource_id": filter.ResourceID} {
		if id != "" && !validate.UUID(id) {
			return filter, page, problem.InvalidField(name, "must be a UUID")
		}
	}
	for name, into := range map[string]**time.Time{"since": &filter.Since, "until": &filter.Until} {
		raw := q.Get(name)
		if raw == "" {
			continue
		}
		at, err := time.Parse(time.RFC3339, raw)
		if err == nil {
			_, err = at.MarshalText()
		}
		if err != nil {
			return filter, page, problem.InvalidField(name, "must be an RFC 3339 time such as 2026-01-31T12:00:00Z")
		}
		*into = &at
	}
	return filter, page, nil
}
