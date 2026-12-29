package httpapi

import (
	"net/http"

	"github.com/LunarLabsLLC/Parcel/backend/internal/attached"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/quotas"
)

func (s *Server) listProjects(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.Tenancy.ListProjects(rq.Context(), rq.Grant, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) createProject(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name        string `json:"name"`
		Slug        string `json:"slug"`
		Description string `json:"description"`
	}](rq)
	if err != nil {
		return err
	}
	project, err := s.Tenancy.CreateProject(rq.Context(), rq.Grant, in.Name, in.Slug, in.Description)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, project)
}

func (s *Server) getProject(rq *transport.Request) error {
	project, err := s.Tenancy.GetProject(rq.Context(), rq.Grant)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, project)
}

func (s *Server) updateProject(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}](rq)
	if err != nil {
		return err
	}
	project, err := s.Tenancy.UpdateProject(rq.Context(), rq.Grant, in.Name, in.Description)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, project)
}

func (s *Server) deleteProject(rq *transport.Request) error {
	if err := s.Tenancy.DeleteProject(rq.Context(), rq.Grant); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) listBuckets(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.Buckets.List(rq.Context(), rq.Grant, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) createBucket(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name       string             `json:"name"`
		Visibility buckets.Visibility `json:"visibility"`
		quotas.Limits
	}](rq)
	if err != nil {
		return err
	}
	bucket, err := s.Buckets.Create(rq.Context(), rq.Grant, rq.Principal.UserID, in.Name, in.Visibility, in.Limits)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, bucket)
}

func (s *Server) getBucket(rq *transport.Request) error {
	bucket, err := s.Buckets.Get(rq.Context(), rq.Grant)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, bucket)
}

func (s *Server) getBucketDependents(rq *transport.Request) error {
	dependents, err := s.Buckets.Dependents(rq.Context(), rq.Grant)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, dependents)
}

func (s *Server) updateBucket(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Visibility *buckets.Visibility `json:"visibility"`
		quotaChange
	}](rq)
	if err != nil {
		return err
	}
	quota, err := in.change()
	if err != nil {
		return err
	}
	bucket, err := s.Buckets.Update(rq.Context(), rq.Grant, buckets.Change{Visibility: in.Visibility, Quota: quota})
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, bucket)
}

func (s *Server) deleteBucket(rq *transport.Request) error {
	if err := s.Buckets.Delete(rq.Context(), rq.Grant, attached.Clear); err != nil {
		return err
	}
	return rq.NoContent()
}
