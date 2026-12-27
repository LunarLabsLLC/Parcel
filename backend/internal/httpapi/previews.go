package httpapi

import (
	"errors"
	"io"
	"net/http"
	"net/netip"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/signing"
	"github.com/LunarLabsLLC/Parcel/backend/internal/webapp"
)

const (
	previewLifetime = 15 * time.Minute
	maxPreviews     = 100
	maxViewerToken  = 512
)

type previewSession struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

type preview struct {
	Key string  `json:"key"`
	URL *string `json:"url"`
}

type previews struct {
	ExpiresAt time.Time      `json:"expires_at"`
	Session   previewSession `json:"session"`
	Data      []preview      `json:"data"`
}

func (s *Server) previewObjects(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Keys []string `json:"keys"`
	}](rq)
	if err != nil {
		return err
	}
	if len(in.Keys) < 1 || len(in.Keys) > maxPreviews {
		return problem.InvalidField("keys", "must have 1 to 100 keys")
	}
	for _, key := range in.Keys {
		if reason := objects.CheckKey(key); reason != "" {
			return problem.InvalidField("keys", "each key "+reason)
		}
	}
	if !s.cfg.ContentIsolated() {
		return problem.Conflict("content_origin_required", "Previews need a separate content origin. Set PARCEL_CONTENT_URL.")
	}
	loc, err := s.locate(rq)
	if err != nil {
		return err
	}
	types, err := s.Objects.PreviewTypes(rq.Context(), loc, in.Keys)
	if err != nil {
		return err
	}
	viewer, expiresAt := rq.Principal.SessionID, time.Now().Add(previewLifetime).Truncate(time.Second)
	out := previews{
		ExpiresAt: expiresAt,
		Session:   previewSession{URL: s.cfg.ContentURL.String() + webapp.PreviewSessionPath, Token: s.Signer.ViewerToken(viewer, expiresAt)},
		Data:      make([]preview, len(in.Keys)),
	}
	for i, key := range in.Keys {
		out.Data[i].Key = key
		if displayable(types[key]) {
			link := s.signedURL(signing.Claims{Method: http.MethodGet, BucketID: loc.BucketID, Key: key, ExpiresAt: expiresAt, Viewer: viewer})
			out.Data[i].URL = &link
		}
	}
	return rq.JSON(http.StatusOK, out)
}

func previewRefused() *problem.Error {
	return problem.Forbidden("preview_session_required", "A preview opens only in the browser that asked for it, while its user is signed in.")
}

func (s *Server) previewCookie() http.Cookie {
	cookie := http.Cookie{Name: "parcel_preview", Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode}
	encrypted := s.cfg.ContentURL.Scheme == "https"
	if encrypted {
		cookie.Name = "__Host-" + cookie.Name
	}
	if encrypted || loopback(s.cfg.ContentURL.Hostname()) {
		cookie.Secure, cookie.Partitioned, cookie.SameSite = true, true, http.SameSiteNoneMode
	}
	return cookie
}

func loopback(host string) bool {
	ip, err := netip.ParseAddr(host)
	return host == "localhost" || err == nil && ip.IsLoopback()
}

func (s *Server) startPreviewSession(w http.ResponseWriter, r *http.Request) {
	secureAPIResponse(w.Header())
	w.Header().Set("Access-Control-Allow-Origin", s.cfg.PublicURL.String())
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		s.fail(w, r, problem.New(http.StatusMethodNotAllowed, "method_not_allowed", "This path accepts POST."))
		return
	}
	if r.Header.Get("Origin") != s.cfg.PublicURL.String() {
		s.fail(w, r, crossOriginRequest())
		return
	}
	token, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxViewerToken))
	if err != nil {
		s.fail(w, r, previewRefused())
		return
	}
	_, expiresAt, err := s.Signer.VerifyViewer(string(token), time.Now())
	if err != nil {
		s.fail(w, r, previewRefused())
		return
	}
	cookie := s.previewCookie()
	cookie.Value, cookie.Expires = string(token), expiresAt
	http.SetCookie(w, &cookie)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) servePreview(w http.ResponseWriter, r *http.Request, bucketID, key string) error {
	cookie, err := r.Cookie(s.previewCookie().Name)
	if err != nil {
		return previewRefused()
	}
	now := time.Now()
	viewer, _, err := s.Signer.VerifyViewer(cookie.Value, now)
	if err != nil {
		return previewRefused()
	}
	if _, err := s.Signer.Verify(http.MethodGet, bucketID, key, viewer, r.URL.Query(), now); errors.Is(err, signing.ErrExpired) {
		return signatureProblem(err)
	} else if err != nil {
		return previewRefused()
	}
	ctx := r.Context()
	principal, err := s.Accounts.SessionPrincipal(ctx, viewer)
	if errors.Is(err, identity.ErrNoSession) {
		return previewRefused()
	}
	if err != nil {
		return err
	}
	loc, err := s.Objects.Locate(ctx, bucketID)
	if err != nil {
		return err
	}
	if _, err := s.Authorizer.Authorize(ctx, principal, authz.Target{Org: loc.OrgID, Project: loc.ProjectID, Bucket: loc.BucketID}, authz.ObjectRead); err != nil {
		return err
	}
	object, err := s.Objects.Get(ctx, loc, key)
	if err != nil {
		return err
	}
	return s.serveObject(w, r, object, policy.Preview, s.disposition(object), neverStored)
}
