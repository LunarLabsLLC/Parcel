package httpapi

import (
	"net/http"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/access"
	"github.com/LunarLabsLLC/Parcel/backend/internal/apikeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
)

func (s *Server) listServiceAccounts(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.Access.ListServiceAccounts(rq.Context(), rq.Grant.OrgID, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) createServiceAccount(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		RoleID      string `json:"role_id"`
	}](rq)
	if err != nil {
		return err
	}
	account, err := s.Access.CreateServiceAccount(rq.Context(), rq.Grant, in.Name, in.Description, in.RoleID)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, account)
}

func serviceAccountID(rq *transport.Request) (string, error) {
	return pathID(rq, "service_account_id", "service account")
}

func (s *Server) getServiceAccount(rq *transport.Request) error {
	id, err := serviceAccountID(rq)
	if err != nil {
		return err
	}
	account, err := s.Access.ServiceAccount(rq.Context(), rq.Grant.OrgID, id)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, account)
}

func (s *Server) updateServiceAccount(rq *transport.Request) error {
	id, err := serviceAccountID(rq)
	if err != nil {
		return err
	}
	in, err := transport.Decode[struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
		RoleID      *string `json:"role_id"`
	}](rq)
	if err != nil {
		return err
	}
	account, err := s.Access.UpdateServiceAccount(rq.Context(), rq.Grant, id, access.ServiceAccountChange(in))
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, account)
}

func (s *Server) deleteServiceAccount(rq *transport.Request) error {
	id, err := serviceAccountID(rq)
	if err != nil {
		return err
	}
	if err := s.Access.DeleteServiceAccount(rq.Context(), rq.Grant, id); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) listServiceAccountProjects(rq *transport.Request) error {
	id, err := serviceAccountID(rq)
	if err != nil {
		return err
	}
	return s.listProjectsOf(rq, authz.Holder{ServiceAccountID: id})
}

func (s *Server) listServiceAccountKeys(rq *transport.Request) error {
	id, err := serviceAccountID(rq)
	if err != nil {
		return err
	}
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.APIKeys.ListOf(rq.Context(), rq.Grant.OrgID, id, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) createServiceAccountKey(rq *transport.Request) error {
	id, err := serviceAccountID(rq)
	if err != nil {
		return err
	}
	in, err := transport.Decode[struct {
		Name      string     `json:"name"`
		Scopes    authz.Set  `json:"scopes"`
		ProjectID *string    `json:"project_id"`
		BucketID  *string    `json:"bucket_id"`
		ExpiresAt *time.Time `json:"expires_at"`
	}](rq)
	if err != nil {
		return err
	}
	key, token, err := s.APIKeys.CreateFor(rq.Context(), rq.Grant, id,
		apikeys.NewKey{Name: in.Name, Scopes: in.Scopes, ProjectID: in.ProjectID, BucketID: in.BucketID, ExpiresAt: in.ExpiresAt})
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, createdAPIKey{APIKey: key, Token: token})
}

func (s *Server) rotateServiceAccountKey(rq *transport.Request) error {
	id, err := serviceAccountID(rq)
	if err != nil {
		return err
	}
	keyID, err := pathID(rq, "api_key_id", "API key")
	if err != nil {
		return err
	}
	in, err := transport.Decode[struct {
		GracePeriodSeconds int64      `json:"grace_period_seconds"`
		ExpiresAt          *time.Time `json:"expires_at"`
	}](rq)
	if err != nil {
		return err
	}
	key, token, err := s.APIKeys.RotateFor(rq.Context(), rq.Grant, id, keyID, gracePeriod(in.GracePeriodSeconds), in.ExpiresAt)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, createdAPIKey{APIKey: key, Token: token})
}

func (s *Server) revokeServiceAccountKey(rq *transport.Request) error {
	id, err := serviceAccountID(rq)
	if err != nil {
		return err
	}
	keyID, err := pathID(rq, "api_key_id", "API key")
	if err != nil {
		return err
	}
	if err := s.APIKeys.RevokeFor(rq.Context(), rq.Grant, id, keyID); err != nil {
		return err
	}
	return rq.NoContent()
}
