package httpapi

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/ratelimit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/publicpage"
	"github.com/LunarLabsLLC/Parcel/backend/internal/shares"
)

const (
	maxTextPreview = 256 << 10
	firstTwoBytes  = "bytes=0-1"
)

var closedShares = map[string]string{
	"share_expired":       "This link has expired",
	"share_limit_reached": "This link has been used up",
	"share_revoked":       "This link was turned off",
}

func shareLocked() error {
	return problem.Forbidden("share_password_required", "This link needs a password. Open it in a browser, or send the password as a form to the address of the link.")
}

type visit struct {
	shares.Share
	loc objects.Location
}

type shareHandler func(w http.ResponseWriter, r *http.Request, v visit) error

func (s *Server) registerSharePages() {
	s.sharePages = http.NewServeMux()
	for pattern, h := range map[string]shareHandler{
		"GET /s/{link}":          s.sharePage,
		"POST /s/{link}":         s.unlockShare,
		"GET /s/{link}/raw":      s.sendShare(s.disposition),
		"GET /s/{link}/download": s.sendShare(func(objects.Object) string { return attachment }),
		"GET /s/{link}/oembed":   s.describeShare,
	} {
		s.sharePages.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			s.openShareRoute(w, r, h)
		})
	}
	s.sharePages.HandleFunc(publicpage.AssetPattern, s.reportAsset)
	s.sharePages.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { s.fail(w, r, problem.NotFound("page")) })
	s.sharePages.HandleFunc(shares.PathPrefix, func(w http.ResponseWriter, r *http.Request) {
		s.openShareRoute(w, r, func(http.ResponseWriter, *http.Request, visit) error { return problem.NotFound("object") })
	})
}

func (s *Server) openShareRoute(w http.ResponseWriter, r *http.Request, h shareHandler) {
	secureContentResponse(w.Header())
	w.Header().Set("X-Robots-Tag", "noindex")
	v, err := s.visitedShare(r)
	if err == nil {
		err = h(w, r, v)
	}
	if errors.Is(err, problem.NotFound("object")) {
		err = problem.NotFound("object")
	}
	if err != nil {
		s.failContent(w, r, err)
	}
}

func (s *Server) linksOpen(ctx context.Context) error {
	current, err := s.Policy.Current(ctx)
	if err != nil {
		return err
	}
	if !current.Exposure.Serves(policy.SignedLink) {
		return policy.ExposureBlocked()
	}
	return nil
}

func (s *Server) visitedShare(r *http.Request) (visit, error) {
	if err := s.linksOpen(r.Context()); err != nil {
		return visit{}, err
	}
	share, err := s.Shares.Find(r.Context(), r.PathValue("link"))
	if err != nil {
		return visit{}, err
	}
	loc, err := s.Objects.Locate(r.Context(), share.BucketID)
	if err != nil {
		return visit{}, err
	}
	return visit{Share: share, loc: loc}, share.Closed()
}

func (s *Server) sharedObject(r *http.Request, v visit) (objects.Object, error) {
	if cookie, err := r.Cookie(s.unlockCookieName()); v.PasswordProtected && (err != nil || !s.Shares.Unlocked(v.Share, cookie.Value)) {
		return objects.Object{}, shareLocked()
	}
	return s.Objects.ByID(r.Context(), v.loc, v.ObjectID)
}

func (s *Server) unlockCookieName() string {
	if s.cfg.ContentURL.Scheme == "https" {
		return "__Secure-parcel_share"
	}
	return "parcel_share"
}

func wantsPage(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "text/html")
}

func (s *Server) sendShare(disposition func(objects.Object) string) shareHandler {
	return func(w http.ResponseWriter, r *http.Request, v visit) error {
		object, err := s.sharedObject(r, v)
		if errors.Is(err, shareLocked()) && wantsPage(r) {
			http.Redirect(w, r, shares.PathPrefix+v.Slug, http.StatusSeeOther)
			return nil
		}
		if err != nil {
			return err
		}
		if v.MaxDownloads != nil {
			for _, partial := range []string{"Range", "If-Range", "If-None-Match", "If-Modified-Since"} {
				r.Header.Del(partial)
			}
		}
		body, err := transport.OpenObject(w, r, s.Objects, object, policy.SignedLink)
		if err != nil {
			return err
		}
		if r.Method == http.MethodGet && r.Header.Get("Range") != firstTwoBytes && !skipsStart(r, object.Size) {
			if err := s.Shares.Claim(r.Context(), v.Share); err != nil {
				return errors.Join(err, body.Close())
			}
		}
		s.sendObject(w, r, object, body, disposition(object), neverStored)
		return nil
	}
}

func skipsStart(r *http.Request, size int64) bool {
	first, last, _ := strings.Cut(strings.TrimPrefix(r.Header.Get("Range"), "bytes="), "-")
	from, err := strconv.ParseInt(first, 10, 64)
	if first == "" {
		var tail int64
		tail, err = strconv.ParseInt(last, 10, 64)
		from = size - tail
	}
	return err == nil && from > 0 && !strings.Contains(last, ",") && r.Header.Get("If-Range") == ""
}

func (s *Server) sharePage(w http.ResponseWriter, r *http.Request, v visit) error {
	w.Header().Add("Vary", "Accept, Cookie")
	object, err := s.sharedObject(r, v)
	if errors.Is(err, shareLocked()) && wantsPage(r) {
		return s.writeShare(w, http.StatusForbidden, v.Share, &publicpage.Lock{}, nil)
	}
	if err != nil {
		return err
	}
	body, err := transport.OpenObject(w, r, s.Objects, object, policy.SignedLink)
	if err != nil {
		return err
	}
	defer body.Close()
	file := &publicpage.SharedFile{
		Name: path.Base(object.Key), Type: object.ContentType, Size: object.Size, SHA256: object.RawChecksum(),
		ExpiresAt: v.ExpiresAt, Downloads: v.Downloads, MaxDownloads: v.MaxDownloads,
	}
	if v.MaxDownloads == nil {
		if file.Preview = previewOf(object.ContentType); file.Preview == publicpage.Text {
			if err := s.readText(r, v.Share, file, body); err != nil {
				return err
			}
		}
	}
	if v.Embed != nil && !v.PasswordProtected {
		file.Embed = &publicpage.Embed{Title: titleOf(v.Share), Description: v.Embed.Description, Color: v.Embed.Color}
	}
	return s.writeShare(w, http.StatusOK, v.Share, nil, file)
}

func (s *Server) readText(r *http.Request, share shares.Share, file *publicpage.SharedFile, body io.Reader) error {
	text, err := io.ReadAll(io.LimitReader(body, maxTextPreview))
	if err != nil {
		return err
	}
	file.Truncated = file.Size > maxTextPreview
	for cut := 0; file.Truncated && cut < utf8.UTFMax && !utf8.Valid(text); cut++ {
		text = text[:len(text)-1]
	}
	if !utf8.Valid(text) || slices.Contains(text, 0) {
		file.Preview = ""
		return nil
	}
	file.Text = string(text)
	if r.Method != http.MethodGet {
		return nil
	}
	return s.Shares.Claim(r.Context(), share)
}

func titleOf(share shares.Share) string {
	if share.Embed.Title != nil {
		return *share.Embed.Title
	}
	return path.Base(share.Key)
}

func previewOf(contentType string) string {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return ""
	}
	kind, subtype, _ := strings.Cut(mediaType, "/")
	switch {
	case kind == "image" || kind == "audio" || kind == "video":
		return kind
	case kind == "text" || kind == "application" && (slices.Contains(textual, subtype) || strings.HasSuffix(subtype, "+json") || strings.HasSuffix(subtype, "+xml")):
		return publicpage.Text
	}
	return ""
}

var textual = []string{"json", "xml", "javascript", "yaml", "toml", "sql", "x-sh", "x-yaml", "x-toml"}

func (s *Server) writeShare(w http.ResponseWriter, status int, share shares.Share, lock *publicpage.Lock, file *publicpage.SharedFile) error {
	page := publicpage.Share{
		Host: s.cfg.ContentURL.Host, URL: share.URL, FileURL: share.FileURL, Lock: lock, File: file,
		ReportURL: s.cfg.PublicURL.String() + "/report#url=" + url.QueryEscape(share.URL),
	}
	if share.ShowSender {
		page.Sender = share.Sender()
	}
	return publicpage.WriteShare(w, status, page)
}

func (s *Server) unlockShare(w http.ResponseWriter, r *http.Request, v visit) error {
	if !v.PasswordProtected {
		http.Redirect(w, r, shares.PathPrefix+v.Slug, http.StatusSeeOther)
		return nil
	}
	if !s.cfg.SecureContent() {
		return shares.NeedsHTTPS()
	}
	if err := parseForm(w, r); err != nil {
		return err
	}
	refuse := func(status int, message string, err error) error {
		if !wantsPage(r) {
			return err
		}
		return s.writeShare(w, status, v.Share, &publicpage.Lock{Problem: message}, nil)
	}
	now := time.Now()
	wait, ok := s.unlocks.Allow(v.ID+" "+ratelimit.ClientKey(reqctx.From(r.Context()).ClientIP), now)
	if ok {
		wait, ok = s.linkUnlocks.Allow(v.ID, now)
	}
	if !ok {
		if _, due := s.guessAlerts.Allow(v.ID, now); due {
			if err := s.Shares.RecordGuessing(r.Context(), v.Share); err != nil {
				return err
			}
		}
		err := tooManyRequests(w, wait)
		seconds, _ := strconv.Atoi(w.Header().Get("Retry-After"))
		return refuse(http.StatusTooManyRequests, "Too many attempts. Try again "+publicpage.In(seconds)+".", err)
	}
	right, err := s.Shares.Verify(r.Context(), v.Share, r.PostForm.Get("password"))
	if err != nil {
		return err
	}
	if !right {
		return refuse(http.StatusForbidden, "That password is wrong. Check it and try again.", problem.Forbidden("share_password_wrong", "The password is wrong."))
	}
	token, expiresAt := s.Shares.Unlock(v.Share)
	http.SetCookie(w, &http.Cookie{
		Name: s.unlockCookieName(), Value: token, Path: shares.PathPrefix + v.Slug, Expires: expiresAt,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
	})
	http.Redirect(w, r, shares.PathPrefix+v.Slug, http.StatusSeeOther)
	return nil
}

type oembed struct {
	Version      string `json:"version"`
	Type         string `json:"type"`
	Title        string `json:"title"`
	AuthorName   string `json:"author_name,omitempty"`
	ProviderName string `json:"provider_name"`
	ProviderURL  string `json:"provider_url"`
}

func (s *Server) describeShare(w http.ResponseWriter, r *http.Request, v visit) error {
	if v.Embed == nil || v.PasswordProtected {
		return problem.NotFound("object")
	}
	object, err := s.sharedObject(r, v)
	if err != nil {
		return err
	}
	body, err := transport.OpenObject(w, r, s.Objects, object, policy.SignedLink)
	if err != nil {
		return err
	}
	if err := body.Close(); err != nil {
		return err
	}
	out := oembed{Version: "1.0", Type: "link", Title: publicpage.Visible(titleOf(v.Share)), ProviderName: "Parcel", ProviderURL: s.cfg.PublicURL.String()}
	if v.ShowSender {
		out.AuthorName = publicpage.Visible(v.Sender())
	}
	transport.WriteJSON(w, http.StatusOK, out)
	return nil
}
