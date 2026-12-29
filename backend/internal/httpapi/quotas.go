package httpapi

import (
	"net/http"
	"strings"

	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/quotas"
)

type quotaChange struct {
	Bytes   transport.Optional[int64] `json:"quota_bytes"`
	Objects transport.Optional[int64] `json:"quota_objects"`
}

func (c quotaChange) change() quotas.Change {
	return quotas.Change{SetBytes: c.Bytes.Set, SetObjects: c.Objects.Set, Limits: quotas.Limits{Bytes: c.Bytes.Value, Objects: c.Objects.Value}}
}

func (s *Server) getOrganizationUsage(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	usage, err := s.Quotas.Usage(rq.Context(), rq.Grant.OrgID, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, usage)
}

func (s *Server) getProjectUsage(rq *transport.Request) error {
	project, err := s.Quotas.Project(rq.Context(), rq.Grant)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, project)
}

func (s *Server) setOwnQuota(rq *transport.Request) error {
	in, err := transport.Decode[quotaChange](rq)
	if err != nil {
		return err
	}
	total, err := s.Quotas.SetOwn(rq.Context(), rq.Grant, in.change())
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, total)
}

func (s *Server) setProjectQuota(rq *transport.Request) error {
	in, err := transport.Decode[quotaChange](rq)
	if err != nil {
		return err
	}
	project, err := s.Quotas.SetProject(rq.Context(), rq.Grant, in.change())
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, project)
}

func (s *Server) listOrganizationQuotas(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	query := rq.URL.Query()
	found, err := s.Quotas.Organizations(rq.Context(), quotas.Filter{Search: strings.TrimSpace(query.Get("search")), State: quotas.State(query.Get("state"))}, page)
	if err != nil {
		return err
	}
	found.OrganizationsPerAccount = s.Tenancy.PerAccount()
	return rq.JSON(http.StatusOK, found)
}

func (s *Server) setOrganizationQuota(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		quotaChange
		ExpectedBytes   transport.Optional[int64] `json:"expected_quota_bytes"`
		ExpectedObjects transport.Optional[int64] `json:"expected_quota_objects"`
	}](rq)
	if err != nil {
		return err
	}
	var fields validate.Fields
	for _, field := range []struct {
		name, hint string
		set        bool
	}{
		{"quota_bytes", "null means no quota", in.Bytes.Set},
		{"quota_objects", "null means no quota", in.Objects.Set},
		{"expected_quota_bytes", "send the quota_bytes that you saw", in.ExpectedBytes.Set},
		{"expected_quota_objects", "send the quota_objects that you saw", in.ExpectedObjects.Set},
	} {
		if !field.set {
			fields.Add(field.name, "is required; "+field.hint)
		}
	}
	if err := fields.Err(); err != nil {
		return err
	}
	organization, err := s.Quotas.Set(rq.Context(), rq.PathValue("organization_id"), in.change().Limits,
		quotas.Limits{Bytes: in.ExpectedBytes.Value, Objects: in.ExpectedObjects.Value})
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, organization)
}

func (s *Server) recountOrganization(rq *transport.Request) error {
	organization, err := s.Quotas.Organization(rq.Context(), rq.PathValue("organization_id"))
	if err != nil {
		return err
	}
	rq.AllowLongResponse()
	counted, corrected, err := s.Buckets.Recount(rq.Context(), organization.ID, organization.Name)
	if err != nil {
		return err
	}
	if organization, err = s.Quotas.Organization(rq.Context(), organization.ID); err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, map[string]any{"organization": organization, "buckets_counted": counted, "buckets_corrected": corrected})
}
