package httpapi

import (
	"net/http"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/apikeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api"
)

type s3Access struct {
	Endpoint   string `json:"endpoint"`
	Region     string `json:"region"`
	Addressing string `json:"addressing"`
}

func (s *Server) s3Access() *s3Access {
	if s.cfg.S3APIURL == nil {
		return nil
	}
	return &s3Access{Endpoint: s.cfg.S3APIURL.String(), Region: s3api.Region, Addressing: "path"}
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
	return rq.JSON(http.StatusOK, list)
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
	access := s.s3Access()
	if access == nil {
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
		S3     *s3Access     `json:"s3"`
	}{key, secret, access})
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
