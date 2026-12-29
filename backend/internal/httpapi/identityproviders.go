package httpapi

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/openid"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/passkeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/providers"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/config"
)

type authentication struct {
	Registration registration         `json:"registration"`
	Password     accountCount         `json:"password"`
	Passkeys     passkeys.Usage       `json:"passkeys"`
	Providers    []providers.Provider `json:"providers"`
	NewProvider  providerDraft        `json:"new_provider"`
}

type registration struct {
	Configured config.Registration `json:"configured"`
	Effective  config.Registration `json:"effective"`
	Missing    []string            `json:"missing"`
}

type accountCount struct {
	Accounts int64 `json:"accounts"`
}

type providerDraft struct {
	ID          string `json:"id"`
	RedirectURL string `json:"redirect_url"`
}

func (s *Server) getAuthentication(rq *transport.Request) error {
	found, err := s.Providers.List(rq.Context())
	if err != nil {
		return err
	}
	withPassword, err := s.Accounts.CountWithPassword(rq.Context())
	if err != nil {
		return err
	}
	usage, err := s.Passkeys.Usage(rq.Context())
	if err != nil {
		return err
	}
	effective, missing, err := s.Accounts.EffectiveRegistration(rq.Context(), s.Pool)
	if err != nil {
		return err
	}
	id := uuid.NewString()
	return rq.JSON(http.StatusOK, authentication{
		Registration: registration{Configured: s.cfg.Registration, Effective: effective, Missing: missing},
		Password:     accountCount{Accounts: withPassword}, Passkeys: usage, Providers: found, NewProvider: providerDraft{ID: id, RedirectURL: s.Providers.RedirectURL(id)},
	})
}

type providerConnection struct {
	Kind         string `json:"kind"`
	Issuer       string `json:"issuer"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

func (s *Server) createIdentityProvider(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		providerConnection
	}](rq)
	if err != nil {
		return err
	}
	created, err := s.Providers.Create(rq.Context(), providers.NewProvider{ID: in.ID, Name: in.Name, Connection: providers.Connection(in.providerConnection)})
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, created)
}

func (s *Server) getIdentityProvider(rq *transport.Request) error {
	found, err := s.Providers.Get(rq.Context(), rq.PathValue("provider_id"))
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, found)
}

func (s *Server) updateIdentityProvider(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name         *string `json:"name"`
		ClientID     *string `json:"client_id"`
		ClientSecret *string `json:"client_secret"`
		Enabled      *bool   `json:"enabled"`
	}](rq)
	if err != nil {
		return err
	}
	changed, err := s.Providers.Update(rq.Context(), rq.PathValue("provider_id"), providers.Change(in))
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, changed)
}

func (s *Server) deleteIdentityProvider(rq *transport.Request) error {
	if err := s.Providers.Delete(rq.Context(), rq.PathValue("provider_id")); err != nil {
		return err
	}
	return rq.NoContent()
}

type providerTest struct {
	Checks []openid.Check `json:"checks"`
}

func (s *Server) testIdentityProvider(rq *transport.Request) error {
	in, err := transport.Decode[providerConnection](rq)
	if err != nil {
		return err
	}
	if err := s.slowDryRuns(rq); err != nil {
		return err
	}
	checks, err := s.Providers.Test(rq.Context(), providers.Connection(in))
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, providerTest{Checks: checks})
}

func (s *Server) testSavedIdentityProvider(rq *transport.Request) error {
	if err := s.slowDryRuns(rq); err != nil {
		return err
	}
	checks, err := s.Providers.TestSaved(rq.Context(), rq.PathValue("provider_id"))
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, providerTest{Checks: checks})
}
