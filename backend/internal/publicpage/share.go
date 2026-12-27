package publicpage

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const Text = "text"

var sharePolicy = "default-src 'none'; style-src " + allowed("share-style") +
	"; font-src 'self'; img-src 'self'; media-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'"

type Share struct {
	Host      string
	URL       string
	FileURL   string
	ReportURL string
	Sender    string
	Lock      *Lock
	File      *SharedFile
}

type Lock struct {
	Problem string
}

type SharedFile struct {
	Name         string
	Type         string
	Size         int64
	SHA256       []byte
	ExpiresAt    *time.Time
	Downloads    int64
	MaxDownloads *int64
	Preview      string
	Text         string
	Truncated    bool
	Embed        *Embed
}

type Embed struct {
	Title       string
	Description *string
	Color       *string
}

type Tile struct{ Icon, Tone string }

var (
	archive = regexp.MustCompile(`zip|\btar\b|compressed`)
	code    = regexp.MustCompile(`[/+](json|javascript|xml)`)
)

func (f SharedFile) Tile() Tile {
	kind, _, _ := strings.Cut(f.Type, "/")
	switch {
	case kind == "image":
		return Tile{"image", "rose"}
	case kind == "audio" || kind == "video":
		return Tile{"video-square", "coral"}
	case archive.MatchString(f.Type):
		return Tile{"box", "amber"}
	case code.MatchString(f.Type):
		return Tile{"code", "blue"}
	case kind == "text":
		return Tile{"document-text", "blue"}
	}
	return Tile{"document-text", "neutral"}
}

func (f SharedFile) Kind() string {
	mediaType, _, _ := strings.Cut(f.Type, ";")
	if mediaType == "application/pdf" {
		return "PDF document"
	}
	kind, _, _ := strings.Cut(mediaType, "/")
	if name := map[string]string{"image": "Image", "audio": "Audio", "video": "Video", "text": "Text"}[kind]; name != "" {
		return name
	}
	if archive.MatchString(mediaType) {
		return "Archive"
	}
	return "File"
}

func (f SharedFile) Weight() string {
	size, unit := float64(f.Size), "bytes"
	for _, next := range []string{"KiB", "MiB", "GiB", "TiB"} {
		if size < 1024 {
			break
		}
		size, unit = size/1024, next
	}
	if unit == "bytes" {
		return fmt.Sprintf("%d bytes", f.Size)
	}
	return fmt.Sprintf("%.1f %s", size, unit)
}

func (f SharedFile) Expires() string {
	return f.ExpiresAt.UTC().Format("2 Jan 2006, 15:04 UTC")
}

func Visible(text string) string {
	return strings.Map(func(r rune) rune {
		if r >= '\u202A' && r <= '\u202E' || r >= '\u2066' && r <= '\u2069' {
			return utf8.RuneError
		}
		return r
	}, text)
}

func WriteShare(w http.ResponseWriter, status int, page Share) error {
	w.Header().Set("Content-Security-Policy", sharePolicy)
	return write(w, status, "share.html", page)
}
