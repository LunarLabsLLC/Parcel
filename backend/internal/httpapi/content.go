package httpapi

import (
	"encoding/base64"
	"errors"
	"mime"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/publicpage"
	"github.com/LunarLabsLLC/Parcel/backend/internal/signing"
)

const contentPrefix = "/c/"

const contentPolicy = "sandbox; default-src 'none'; img-src 'self' data:; media-src 'self'; style-src 'unsafe-inline'"

const (
	attachment = "attachment"
	inline     = "inline"

	cloudflareCache = "Cloudflare-CDN-Cache-Control"
	revalidated     = "public, no-cache"
	neverStored     = "private, no-store"
)

var uncacheable = regexp.MustCompile(`(?i)\b(no-store|private)\b`)

func (s *Server) serveContentRoute(w http.ResponseWriter, r *http.Request) {
	secureContentResponse(w.Header())
	err := s.serveContent(w, r)
	if err == nil {
		return
	}
	w.Header().Del(cloudflareCache)
	status, notice := http.StatusNotFound, publicpage.Notice{Title: "This file is not available", Sentence: "Check the link, or ask whoever sent it to you."}
	switch {
	case errors.Is(err, policy.AwaitingScan()):
		wait, _ := strconv.Atoi(w.Header().Get("Retry-After"))
		status, notice = http.StatusServiceUnavailable, publicpage.Notice{Title: "This file is being checked", Sentence: "Try again " + publicpage.In(wait) + ".", Retry: true}
	case errors.Is(err, policy.ExposureBlocked()):
		status, notice.Sentence = http.StatusForbidden, "Public sharing is turned off on this server."
	case !errors.Is(err, problem.NotFound("object")):
		s.fail(w, r, err)
		return
	}
	w.Header().Add("Vary", "Accept")
	if r.Method == http.MethodPut || !strings.Contains(r.Header.Get("Accept"), "text/html") {
		s.fail(w, r, err)
		return
	}
	if err := publicpage.WriteNotice(w, status, notice); err != nil {
		s.fail(w, r, err)
	}
}

func secureContentResponse(h http.Header) {
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Expose-Headers", "Content-Disposition, Content-Range, ETag, Repr-Digest, X-Request-Id")
	h.Set("Content-Security-Policy", contentPolicy)
	h.Set("Cross-Origin-Resource-Policy", "cross-origin")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
}

func (s *Server) serveContent(w http.ResponseWriter, r *http.Request) error {
	bucketID, key, found := strings.Cut(strings.TrimPrefix(r.URL.Path, contentPrefix), "/")
	if !found || objects.CheckKey(key) != "" {
		return problem.NotFound("object")
	}
	method := r.Method
	switch method {
	case http.MethodHead:
		method = http.MethodGet
	case http.MethodGet, http.MethodPut:
	case http.MethodOptions:
		w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, PUT")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, If-None-Match, Range, X-Checksum-Sha256")
		w.Header().Set("Access-Control-Max-Age", "600")
		w.WriteHeader(http.StatusNoContent)
		return nil
	default:
		w.Header().Set("Allow", "GET, HEAD, PUT, OPTIONS")
		return problem.New(http.StatusMethodNotAllowed, "method_not_allowed", "Content URLs accept GET, HEAD and PUT.")
	}
	query := r.URL.Query()
	signed := query.Has("signature")
	if signed && method == http.MethodGet && query.Has("preview") {
		return s.servePreview(w, r, bucketID, key)
	}
	audience := policy.PublicLink
	if signed {
		audience = policy.SignedLink
	}
	current, err := s.Policy.Current(r.Context())
	if err != nil {
		return err
	}
	if method == http.MethodGet && !current.Exposure.Serves(audience) {
		return policy.ExposureBlocked()
	}
	var claims signing.Claims
	if signed {
		if claims, err = s.Signer.Verify(method, bucketID, key, "", query, time.Now()); err != nil {
			return signatureProblem(err)
		}
	}
	loc, err := s.Objects.Locate(r.Context(), bucketID)
	if err != nil {
		return err
	}
	if method == http.MethodPut {
		if !signed {
			return problem.Forbidden("signature_required", "Uploads to a content URL need a signature.")
		}
		return s.receiveSigned(w, r, loc, claims)
	}
	if !signed && !loc.Public {
		return problem.NotFound("object")
	}
	object, err := s.Objects.Get(r.Context(), loc, key)
	if err != nil {
		return err
	}
	cacheControl := revalidated
	if owner := object.CacheControl; owner != nil && (current.PublicExposure == policy.Allowed || uncacheable.MatchString(*owner)) {
		cacheControl = *owner
	}
	if signed {
		cacheControl = neverStored
	} else if cacheControl == revalidated || uncacheable.MatchString(cacheControl) {
		w.Header().Set(cloudflareCache, revalidated)
	}
	return s.serveObject(w, r, object, audience, s.disposition(object), cacheControl)
}

func (s *Server) disposition(object objects.Object) string {
	if s.cfg.ContentIsolated() && displayable(object.ContentType) {
		return inline
	}
	return attachment
}

func signatureProblem(err error) error {
	if errors.Is(err, signing.ErrExpired) {
		return problem.Forbidden("signature_expired", "This link has expired.")
	}
	return problem.Forbidden("signature_invalid", "This link is not valid.")
}

func (s *Server) receiveSigned(w http.ResponseWriter, r *http.Request, loc objects.Location, claims signing.Claims) error {
	if claims.ContentType != "" && r.Header.Get("Content-Type") != claims.ContentType {
		return problem.Forbidden("content_type_mismatch", "This link only accepts Content-Type "+claims.ContentType+".")
	}
	rq := &transport.Request{Request: r.WithContext(audit.WithSignedURL(r.Context())), W: w}
	object, created, err := s.receiveObject(rq, loc, claims.Key, claims.MaxSize)
	if err != nil {
		return err
	}
	if created {
		return rq.JSON(http.StatusCreated, object)
	}
	return rq.JSON(http.StatusOK, object)
}

func displayable(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	kind, _, _ := strings.Cut(mediaType, "/")
	return kind == "image" || kind == "audio" || kind == "video" || mediaType == "text/plain" || mediaType == "application/pdf"
}

var singleRange = regexp.MustCompile(`^bytes=\d+-(\d+)$`)

func (s *Server) serveObject(w http.ResponseWriter, r *http.Request, object objects.Object, audience policy.Audience, disposition, cacheControl string) error {
	var readEnd int64
	if match := singleRange.FindStringSubmatch(r.Header.Get("Range")); match != nil {
		if last, err := strconv.ParseInt(match[1], 10, 64); err == nil {
			readEnd = last + 1
		}
	}
	body, err := s.Objects.Content(r.Context(), object, audience, readEnd)
	if errors.Is(err, policy.AwaitingScan()) {
		w.Header().Set("Retry-After", strconv.Itoa(int(object.ScanWait().Seconds())))
	}
	if err != nil {
		return err
	}
	defer body.Close()
	h := w.Header()
	h.Set("Content-Type", object.ContentType)
	h.Set("Content-Disposition", contentDisposition(disposition, object.Key))
	h.Set("Cache-Control", cacheControl)
	h.Set("ETag", object.ETag)
	if sum := object.RawChecksum(); sum != nil {
		h.Set("Repr-Digest", "sha-256=:"+base64.StdEncoding.EncodeToString(sum)+":")
	}
	http.ServeContent(transport.IdleWriter{ResponseWriter: w}, r, "", object.UpdatedAt, body)
	if err := body.Failure(); err != nil && r.Context().Err() == nil {
		s.log.ErrorContext(r.Context(), "download stopped early", "object_id", object.ID, "error", err)
	}
	return nil
}

func contentDisposition(disposition, key string) string {
	name := path.Base(key)
	if formatted := mime.FormatMediaType(disposition, map[string]string{"filename": name}); formatted != "" {
		return formatted
	}
	return disposition
}
