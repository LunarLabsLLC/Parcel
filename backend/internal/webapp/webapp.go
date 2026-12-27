package webapp

import (
	"bytes"
	"crypto/rand"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"regexp"
	"strings"
)

//go:embed all:bundle
var bundle embed.FS

func Bundle() (fs.FS, error) {
	return fs.Sub(bundle, "bundle/dist")
}

const (
	PreviewSessionPath = "/preview-session"

	hashedDir = "_app/"
)

type App struct {
	files       fs.FS
	index       []byte
	placeholder []byte
	policy      string
}

var nonceMeta = regexp.MustCompile(`<meta property="csp-nonce" (nonce="[^"]+")`)

func New(files fs.FS, contentOrigin string) (*App, error) {
	index, err := fs.ReadFile(files, "index.html")
	if errors.Is(err, fs.ErrNotExist) {
		return &App{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read web app: %w", err)
	}
	match := nonceMeta.FindSubmatch(index)
	if match == nil {
		return nil, errors.New("the web app was built without a CSP nonce; set html.cspNonce in web/vite.config.ts")
	}
	connections := "'self'"
	if contentOrigin != "" {
		connections += " " + contentOrigin + PreviewSessionPath
	}
	policy := "default-src 'none'; script-src 'self' 'nonce-%[1]s'; style-src 'self' 'nonce-%[1]s'; font-src 'self'; " +
		"connect-src " + connections + "; manifest-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'; img-src 'self' data:"
	if contentOrigin != "" {
		policy += " " + contentOrigin + "; media-src " + contentOrigin + "; frame-src " + contentOrigin
	}
	return &App{files: files, index: index, placeholder: match[1], policy: policy}, nil
}

func (a *App) Serve(w http.ResponseWriter, r *http.Request) bool {
	if a.index == nil || (r.Method != http.MethodGet && r.Method != http.MethodHead) || strings.HasPrefix(r.URL.Path, "/api/") {
		return false
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	hashed := strings.HasPrefix(name, hashedDir)
	if info, err := fs.Stat(a.files, name); err == nil && info.Mode().IsRegular() && name != "index.html" {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		if hashed {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		http.FileServerFS(a.files).ServeHTTP(w, r)
		return true
	}
	if hashed || !strings.Contains(r.Header.Get("Accept"), "text/html") {
		return false
	}
	nonce := rand.Text()
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", fmt.Sprintf(a.policy, nonce))
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	_, _ = w.Write(bytes.ReplaceAll(a.index, a.placeholder, []byte(`nonce="`+nonce+`"`)))
	return true
}
