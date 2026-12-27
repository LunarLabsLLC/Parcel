package httpapi

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/cases"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/publicpage"
)

const maxReportFormBytes = 256 << 10

func (s *Server) reportPage(w http.ResponseWriter, r *http.Request) {
	page, status := publicpage.Report{Host: s.cfg.PublicURL.Host, FileHost: s.cfg.ContentURL.Host}, http.StatusOK
	if r.Method == http.MethodPost {
		if err := s.crossOrigin.Check(r); err != nil {
			s.fail(w, r, crossOriginRequest())
			return
		}
		status = s.receiveReportForm(w, r, &page)
	}
	current, err := s.Policy.Current(r.Context())
	if err != nil {
		s.log.WarnContext(r.Context(), "report page has no retention time", "error", err)
	}
	page.RetentionDays = current.RetentionDays
	if err := publicpage.WriteReport(w, status, page); err != nil {
		s.fail(w, r, err)
	}
}

func (s *Server) reportAsset(w http.ResponseWriter, r *http.Request) {
	if !publicpage.ServeAsset(w, r) {
		s.fail(w, r, problem.NotFound("page"))
	}
}

func (s *Server) receiveReportForm(w http.ResponseWriter, r *http.Request, page *publicpage.Report) int {
	err := parseForm(w, r)
	page.Values = plain(r.PostForm)
	if err == nil {
		var receipt cases.Receipt
		if receipt, err = s.acceptReport(w, r, page.Values.Get("url"), reportFrom(page.Values)); err == nil {
			page.Receipt = &receipt
			return http.StatusAccepted
		}
	}
	id := reqctx.From(r.Context()).RequestID
	refusal := transport.Explain(r, s.log.With("request_id", id), err)
	switch {
	case len(refusal.Fields) > 0:
		page.Invalid = refusal.Fields
	case refusal.Status == http.StatusTooManyRequests:
		wait, _ := strconv.Atoi(w.Header().Get("Retry-After"))
		page.Alert = &publicpage.Alert{Tone: "caution", Icon: "warning", Text: "Too many reports from your network.", WaitSeconds: wait}
	default:
		page.Alert = &publicpage.Alert{Tone: "danger", Icon: "danger", RequestID: id,
			Text: "Parcel could not take the report, and nothing was stored. Try again, or write to the operator."}
	}
	return refusal.Status
}

func parseForm(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxReportFormBytes)
	err := r.ParseForm()
	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
		return problem.New(http.StatusRequestEntityTooLarge, "body_too_large", "The form is too large.")
	}
	if err != nil {
		return problem.New(http.StatusBadRequest, "malformed_form", "The form cannot be read.")
	}
	return nil
}

func plain(form url.Values) url.Values {
	clean := strings.NewReplacer("\r\n", "\n", "\x00", "")
	values := url.Values{}
	for name := range form {
		values.Set(name, strings.ToValidUTF8(clean.Replace(form.Get(name)), ""))
	}
	return values
}

func reportFrom(form url.Values) cases.NewReport {
	given := func(name string) *string {
		if value := form.Get(name); strings.TrimSpace(value) != "" {
			return &value
		}
		return nil
	}
	report := cases.NewReport{GoodFaith: form.Has("good_faith"), Report: cases.Report{
		Category: form.Get("category"), Description: form.Get("description"),
		ReporterName: given("reporter_name"), ReporterEmail: given("reporter_email"),
	}}
	if report.Report.Category == cases.CategoryCopyright {
		report.Report.CopyrightWork, report.Report.CopyrightSignature = given("copyright_work"), given("copyright_signature")
		report.CopyrightAllowed = form.Has("copyright_authorized")
	}
	return report
}
