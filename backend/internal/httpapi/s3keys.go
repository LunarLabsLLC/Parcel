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

func (s *Server) requireS3() (*s3Access, error) {
	access := s.s3Access()
	if access == nil {
		return nil, problem.Conflict("s3_endpoint_disabled", "The operator of this instance has not turned on the S3 endpoint. It needs PARCEL_S3_API_URL.")
	}
	return access, nil
}

type createdS3Key struct {
	Key    apikeys.S3Key `json:"s3_key"`
	Secret string        `json:"secret_access_key"`
	S3     *s3Access     `json:"s3"`
}

func (s *Server) listS3Keys(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.APIKeys.ListS3(rq.Context(), rq.Grant.OrgID, "", page)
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
	access, err := s.requireS3()
	if err != nil {
		return err
	}
	if !in.ExpiresAt.Set {
		return expiryRequired()
	}
	key, secret, err := s.APIKeys.CreateS3(rq.Context(), rq.Grant, apikeys.NewKey{
		Name: in.Name, Scopes: in.Scopes, ProjectID: in.ProjectID, BucketID: in.BucketID, ExpiresAt: in.ExpiresAt.Value,
	})
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, createdS3Key{key, secret, access})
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

func (s *Server) listServiceAccountS3Keys(rq *transport.Request) error {
	id, err := serviceAccountID(rq)
	if err != nil {
		return err
	}
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.APIKeys.ListS3Of(rq.Context(), rq.Grant.OrgID, id, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) createServiceAccountS3Key(rq *transport.Request) error {
	id, err := serviceAccountID(rq)
	if err != nil {
		return err
	}
	in, err := transport.Decode[struct {
		Name     string    `json:"name"`
		Scopes   authz.Set `json:"scopes"`
		BucketID *string   `json:"bucket_id"`
		Prefix   *string   `json:"prefix"`
		keyEnd
	}](rq)
	if err != nil {
		return err
	}
	if err := in.check(); err != nil {
		return err
	}
	access, err := s.requireS3()
	if err != nil {
		return err
	}
	key, secret, err := s.APIKeys.CreateS3For(rq.Context(), rq.Grant, id,
		apikeys.NewKey{Name: in.Name, Scopes: in.Scopes, BucketID: in.BucketID, Prefix: in.Prefix, ExpiresAt: in.ExpiresAt.Value})
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, createdS3Key{key, secret, access})
}

func s3KeyOfAccount(rq *transport.Request) (accountID, keyID string, err error) {
	if accountID, err = serviceAccountID(rq); err == nil {
		keyID, err = pathID(rq, "s3_key_id", "S3 access key")
	}
	return accountID, keyID, err
}

func (s *Server) rotateServiceAccountS3Key(rq *transport.Request) error {
	id, keyID, err := s3KeyOfAccount(rq)
	if err != nil {
		return err
	}
	grace, ends, err := rotation(rq)
	if err != nil {
		return err
	}
	access, err := s.requireS3()
	if err != nil {
		return err
	}
	key, secret, err := s.APIKeys.RotateS3For(rq.Context(), rq.Grant, id, keyID, grace, ends)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, createdS3Key{key, secret, access})
}

func (s *Server) revokeServiceAccountS3Key(rq *transport.Request) error {
	id, keyID, err := s3KeyOfAccount(rq)
	if err != nil {
		return err
	}
	if err := s.APIKeys.RevokeS3For(rq.Context(), rq.Grant, id, keyID); err != nil {
		return err
	}
	return rq.NoContent()
}
