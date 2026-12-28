package httpapi

import (
	"net/http"
	"strings"

	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/quotas"
)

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
	return rq.JSON(http.StatusOK, found)
}

func (s *Server) setOrganizationQuota(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		QuotaBytes transport.Optional[int64] `json:"quota_bytes"`
		Expected   transport.Optional[int64] `json:"expected_quota_bytes"`
	}](rq)
	if err != nil {
		return err
	}
	var fields validate.Fields
	if !in.QuotaBytes.Set {
		fields.Add("quota_bytes", "is required; null means no quota")
	}
	if !in.Expected.Set {
		fields.Add("expected_quota_bytes", "is required; send the quota_bytes that you saw")
	}
	if err := fields.Err(); err != nil {
		return err
	}
	organization, err := s.Quotas.Set(rq.Context(), rq.PathValue("organization_id"), in.QuotaBytes.Value, in.Expected.Value)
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
