package publicpage

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"net/http"
)

//go:embed templates brand
var files embed.FS

var pages = parsePages()

var reportPolicy = "default-src 'none'; script-src " + allowed("script") + "; style-src " + allowed("report-style") +
	"; font-src 'self'; img-src 'self'; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'"

func parsePages() *template.Template {
	set := template.Must(template.New("").Funcs(template.FuncMap{"asset": assetPath, "visible": Visible}).ParseFS(files, "templates/*.html", "templates/report.js", "brand/*.svg"))
	template.Must(set.New("notice-style").Parse(styleElement("page.css")))
	template.Must(set.New("report-style").Parse(styleElement("page.css", "report.css", "fonts.css")))
	template.Must(set.New("share-style").Parse(styleElement("page.css", "report.css", "share.css", "fonts.css")))
	return set
}

func allowed(element string) string {
	var block bytes.Buffer
	if err := pages.ExecuteTemplate(&block, element, nil); err != nil {
		panic(err)
	}
	_, content, _ := bytes.Cut(block.Bytes(), []byte(">"))
	digest := sha256.Sum256(content[:bytes.LastIndex(content, []byte("</"))])
	return "'sha256-" + base64.StdEncoding.EncodeToString(digest[:]) + "'"
}

func read(name string) string {
	content, err := files.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return string(content)
}

func write(w http.ResponseWriter, status int, name string, data any) error {
	var page bytes.Buffer
	if err := pages.ExecuteTemplate(&page, name, data); err != nil {
		return fmt.Errorf("render %s: %w", name, err)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = page.WriteTo(w)
	return nil
}

type Notice struct {
	Title    string
	Sentence string
	Retry    bool
}

func WriteNotice(w http.ResponseWriter, status int, notice Notice) error {
	return write(w, status, "notice.html", notice)
}

func In(seconds int) string {
	count, unit := seconds, "second"
	if seconds >= 60 {
		count, unit = (seconds+59)/60, "minute"
	}
	if count != 1 {
		unit += "s"
	}
	return fmt.Sprintf("in %d %s", count, unit)
}
