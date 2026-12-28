package httpapi

import (
	"net/http"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/access"
	"github.com/LunarLabsLLC/Parcel/backend/internal/apikeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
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

func (s *Server) disableServiceAccount(rq *transport.Request) error {
	return s.setServiceAccountDisabled(rq, true)
}

func (s *Server) enableServiceAccount(rq *transport.Request) error {
	return s.setServiceAccountDisabled(rq, false)
}

func (s *Server) setServiceAccountDisabled(rq *transport.Request, disabled bool) error {
	id, err := serviceAccountID(rq)
	if err != nil {
		return err
	}
	account, err := s.Access.SetServiceAccountDisabled(rq.Context(), rq.Grant, id, disabled)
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

func (s *Server) getServiceAccountSettings(rq *transport.Request) error {
	lifetimes, err := s.Access.KeyLifetimes(rq.Context(), rq.Grant.OrgID)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, lifetimes)
}

func (s *Server) setServiceAccountSettings(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		MaxKeyLifetimeDays int `json:"max_key_lifetime_days"`
	}](rq)
	if err != nil {
		return err
	}
	lifetimes, err := s.Access.LimitKeyLifetimes(rq.Context(), rq.Grant, in.MaxKeyLifetimeDays)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, lifetimes)
}

type keyEnd struct {
	ExpiresAt transport.Optional[time.Time] `json:"expires_at"`
}

func (e keyEnd) check() error {
	if e.ExpiresAt.Set && e.ExpiresAt.Value == nil {
		return problem.InvalidField("expires_at", "must be a time, because a key of a service account always ends")
	}
	return nil
}

func rotation(rq *transport.Request) (grace time.Duration, ends *time.Time, err error) {
	in, err := transport.Decode[struct {
		GracePeriodSeconds *int64 `json:"grace_period_seconds"`
		keyEnd
	}](rq)
	if err == nil {
		err = in.check()
	}
	grace = apikeys.DefaultGrace
	if in.GracePeriodSeconds != nil {
		grace = gracePeriod(*in.GracePeriodSeconds)
	}
	return grace, in.ExpiresAt.Value, err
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
		Name      string    `json:"name"`
		Scopes    authz.Set `json:"scopes"`
		ProjectID *string   `json:"project_id"`
		BucketID  *string   `json:"bucket_id"`
		keyEnd
	}](rq)
	if err != nil {
		return err
	}
	if err := in.check(); err != nil {
		return err
	}
	key, token, err := s.APIKeys.CreateFor(rq.Context(), rq.Grant, id,
		apikeys.NewKey{Name: in.Name, Scopes: in.Scopes, ProjectID: in.ProjectID, BucketID: in.BucketID, ExpiresAt: in.ExpiresAt.Value})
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
	grace, ends, err := rotation(rq)
	if err != nil {
		return err
	}
	key, token, err := s.APIKeys.RotateFor(rq.Context(), rq.Grant, id, keyID, grace, ends)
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

func (s *Server) listKeyNotices(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.KeyNotices.List(rq.Context(), rq.Grant.OrgID, rq.Grant.UserID, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) seeKeyNotices(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Through time.Time `json:"through"`
	}](rq)
	if err != nil {
		return err
	}
	if in.Through.IsZero() {
		return problem.InvalidField("through", "must be the noticed_at of a notice")
	}
	if err := s.KeyNotices.See(rq.Context(), rq.Grant.OrgID, rq.Grant.UserID, in.Through); err != nil {
		return err
	}
	return rq.NoContent()
}
