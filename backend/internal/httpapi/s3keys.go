package httpapi

import (
	"net/http"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/apikeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api"
)

type s3Endpoint struct {
	Endpoint *string `json:"endpoint"`
	Region   string  `json:"region"`
}

func (s *Server) s3Endpoint() s3Endpoint {
	e := s3Endpoint{Region: s3api.Region}
	if s.cfg.S3APIURL != nil {
		origin := s.cfg.S3APIURL.String()
		e.Endpoint = &origin
	}
	return e
}

func (s *Server) listS3Keys(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.APIKeys.ListS3(rq.Context(), rq.Grant.OrgID, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, struct {
		paging.List[apikeys.S3Key]
		s3Endpoint
	}{list, s.s3Endpoint()})
}

func (s *Server) createS3Key(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name      string                        `json:"name"`
		Scopes    authz.Set                     `json:"scopes"`
		ProjectID *string                       `json:"project_id"`
		BucketID  *string                       `json:"bucket_id"`
		ExpiresAt transport.Optional[time.Time] `json:"expires_at"`
	}](rq)
	if err != nil {
		return err
	}
	if s.cfg.S3APIURL == nil {
		return problem.Conflict("s3_endpoint_disabled", "The operator of this instance has not turned on the S3 endpoint. It needs PARCEL_S3_API_URL.")
	}
	if !in.ExpiresAt.Set {
		return expiryRequired()
	}
	key, secret, err := s.APIKeys.CreateS3(rq.Context(), rq.Grant, rq.Principal.UserID, apikeys.NewS3Key{
		NewKey: apikeys.NewKey{Name: in.Name, Scopes: in.Scopes, ProjectID: in.ProjectID, ExpiresAt: in.ExpiresAt.Value}, BucketID: in.BucketID,
	})
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, struct {
		Key    apikeys.S3Key `json:"s3_key"`
		Secret string        `json:"secret_access_key"`
		s3Endpoint
	}{key, secret, s.s3Endpoint()})
}

func (s *Server) revokeS3Key(rq *transport.Request) error {
	id, err := pathID(rq, "s3_key_id", "S3 access key")
	if err != nil {
		return err
	}
	if err := s.APIKeys.RevokeS3(rq.Context(), rq.Grant, rq.Principal.UserID, id); err != nil {
		return err
	}
	return rq.NoContent()
}
