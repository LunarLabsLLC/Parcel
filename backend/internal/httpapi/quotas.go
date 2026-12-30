package httpapi

import (
	"net/http"
	"strings"

	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/quotas"
)

type quotaChange struct {
	Bytes           transport.Optional[int64] `json:"quota_bytes"`
	Objects         transport.Optional[int64] `json:"quota_objects"`
	ExpectedBytes   transport.Optional[int64] `json:"expected_quota_bytes"`
	ExpectedObjects transport.Optional[int64] `json:"expected_quota_objects"`
}

func (c quotaChange) change() (quotas.Change, error) {
	var fields validate.Fields
	for _, field := range []struct {
		name          string
		set, expected bool
	}{{"quota_bytes", c.Bytes.Set, c.ExpectedBytes.Set}, {"quota_objects", c.Objects.Set, c.ExpectedObjects.Set}} {
		if field.set && !field.expected {
			fields.Add("expected_"+field.name, "is required; send the "+field.name+" that you saw")
		}
	}
	return quotas.Change{
		SetBytes: c.Bytes.Set, SetObjects: c.Objects.Set, Limits: quotas.Limits{Bytes: c.Bytes.Value, Objects: c.Objects.Value},
		Expected: quotas.Limits{Bytes: c.ExpectedBytes.Value, Objects: c.ExpectedObjects.Value},
	}, fields.Err()
}

func (s *Server) getOrganizationUsage(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	usage, err := s.Quotas.Usage(rq.Context(), rq.Grant, page)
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
	change, err := in.change()
	if err != nil {
		return err
	}
	total, err := s.Quotas.SetOwn(rq.Context(), rq.Grant, change)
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
	change, err := in.change()
	if err != nil {
		return err
	}
	project, err := s.Quotas.SetProject(rq.Context(), rq.Grant, change)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, project)
}

func (s *Server) listRunningUploads(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	running, err := s.Quotas.Running(rq.Context(), rq.Grant, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, running)
}

func (s *Server) endRunningUploads(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		IDs []string `json:"ids"`
	}](rq)
	if err != nil {
		return err
	}
	result, err := s.Quotas.EndRunning(rq.Context(), rq.Grant, in.IDs)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, result)
}

func (s *Server) countRunningUploads(rq *transport.Request) error {
	held, err := s.Quotas.RunningIn(rq.Context(), rq.PathValue("organization_id"))
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, held)
}

func (s *Server) endAllRunningUploads(rq *transport.Request) error {
	held, err := s.Quotas.EndAllRunning(rq.Context(), rq.PathValue("organization_id"))
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, held)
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
	in, err := transport.Decode[quotaChange](rq)
	if err != nil {
		return err
	}
	var missing validate.Fields
	if !in.Bytes.Set {
		missing.Add("quota_bytes", "is required; null means no quota")
	}
	if !in.Objects.Set {
		missing.Add("quota_objects", "is required; null means no quota")
	}
	if err := missing.Err(); err != nil {
		return err
	}
	change, err := in.change()
	if err != nil {
		return err
	}
	organization, err := s.Quotas.Set(rq.Context(), rq.PathValue("organization_id"), change)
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
