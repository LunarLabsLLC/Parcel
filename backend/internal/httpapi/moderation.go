package httpapi

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/cases"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/ratelimit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/shares"
)

func (s *Server) acceptReport(w http.ResponseWriter, r *http.Request, link string, report cases.NewReport) (cases.Receipt, error) {
	var err error
	if report.BucketID, report.Key, report.ObjectID, err = s.reportedFile(r.Context(), link); err != nil {
		return cases.Receipt{}, err
	}
	if err := report.Check(); err != nil {
		return cases.Receipt{}, err
	}
	if wait, ok := s.reports.Allow(ratelimit.ClientKey(reqctx.From(r.Context()).ClientIP), time.Now()); !ok {
		return cases.Receipt{}, tooManyRequests(w, wait)
	}
	return s.Cases.Report(r.Context(), report)
}

func (s *Server) reportAbuse(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		URL         string `json:"url"`
		Category    string `json:"category"`
		Description string `json:"description"`
		GoodFaith   bool   `json:"good_faith"`
		Contact     *struct {
			Name  *string `json:"name"`
			Email *string `json:"email"`
		} `json:"contact"`
		Copyright *struct {
			Work       string `json:"work"`
			Signature  string `json:"signature"`
			Authorized bool   `json:"authorized"`
		} `json:"copyright"`
	}](rq)
	if err != nil {
		return err
	}
	report := cases.NewReport{GoodFaith: in.GoodFaith, Report: cases.Report{Category: in.Category, Description: in.Description}}
	if in.Contact != nil {
		report.Report.ReporterName, report.Report.ReporterEmail = in.Contact.Name, in.Contact.Email
	}
	if in.Copyright != nil {
		report.Report.CopyrightWork, report.Report.CopyrightSignature = &in.Copyright.Work, &in.Copyright.Signature
		report.CopyrightAllowed = in.Copyright.Authorized
	}
	receipt, err := s.acceptReport(rq.W, rq.Request, in.URL, report)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusAccepted, receipt)
}

func (s *Server) reportedFile(ctx context.Context, link string) (bucketID, key, objectID string, err error) {
	u, _ := url.Parse(strings.TrimSpace(link))
	if u == nil || !slices.Contains(s.hosts, strings.ToLower(u.Host)) {
		return "", "", "", nil
	}
	if rest, isShare := strings.CutPrefix(u.Path, shares.PathPrefix); isShare {
		slug, _, _ := strings.Cut(rest, "/")
		return s.Shares.Reported(ctx, slug)
	}
	path, isContent := strings.CutPrefix(u.Path, contentPrefix)
	bucketID, key, found := strings.Cut(path, "/")
	if !isContent || !found || !validate.UUID(bucketID) || objects.CheckStoredKey(key) != "" {
		return "", "", "", nil
	}
	return strings.ToLower(bucketID), key, "", nil
}

func (s *Server) moderationSummary(rq *transport.Request) error {
	summary, err := s.Cases.Summary(rq.Context())
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, summary)
}

func (s *Server) listModerationCases(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	q := rq.URL.Query()
	filter := cases.Filter{
		Status: q.Get("status"), Categories: q["category"], OrganizationID: q.Get("organization_id"),
		Reference: q.Get("reference"), Sort: q.Get("sort"),
	}
	if raw := q.Get("legal_hold"); raw != "" {
		onHold, err := strconv.ParseBool(raw)
		if err != nil {
			return problem.InvalidField("legal_hold", "must be true or false")
		}
		filter.LegalHold = &onHold
	}
	list, err := s.Cases.List(rq.Context(), filter, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) getModerationCase(rq *transport.Request) error {
	detail, err := s.Cases.Get(rq.Context(), rq.PathValue("case_id"))
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, detail)
}

func (s *Server) actOnModerationCase(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		ExpectedUpdatedAt *time.Time `json:"expected_updated_at"`
		Action            string     `json:"action"`
		Note              string     `json:"note"`
		OwnerNotice       *string    `json:"owner_notice"`
		DisableAccounts   bool       `json:"disable_accounts"`
	}](rq)
	if err != nil {
		return err
	}
	if in.Action == cases.ReleaseHold {
		if err := rq.Principal.NeedsSignInWithin(authz.FreshSignIn); err != nil {
			return err
		}
	}
	detail, err := s.Cases.Act(rq.Context(), rq.PathValue("case_id"), cases.Action{
		ExpectedUpdatedAt: in.ExpectedUpdatedAt, Kind: in.Action, Note: in.Note, OwnerNotice: in.OwnerNotice, DisableAccounts: in.DisableAccounts,
	})
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, detail)
}

func (s *Server) getModerationPolicy(rq *transport.Request) error {
	current, err := s.Policy.Current(rq.Context())
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, current)
}

func decodePolicyChange(rq *transport.Request) (policy.Change, error) {
	in, err := transport.Decode[struct {
		ExpectedUpdatedAt   *time.Time                                `json:"expected_updated_at"`
		PublicExposure      *string                                   `json:"public_exposure"`
		Attestation         transport.Optional[policy.NewAttestation] `json:"hash_scan_attestation"`
		ScanPublic          *bool                                     `json:"scan_public"`
		ScanPrivate         *bool                                     `json:"scan_private"`
		PublicWithoutScan   *string                                   `json:"public_without_scan"`
		MalwareAction       *string                                   `json:"malware_action"`
		OversizeAction      *string                                   `json:"oversize_action"`
		AllowedContentTypes []string                                  `json:"allowed_content_types"`
		BlockedContentTypes []string                                  `json:"blocked_content_types"`
		MaxObjectBytes      transport.Optional[int64]                 `json:"max_object_bytes"`
		RetentionDays       *int                                      `json:"retention_days"`
	}](rq)
	return policy.Change{
		ExpectedUpdatedAt: in.ExpectedUpdatedAt,
		PublicExposure:    in.PublicExposure, SetAttestation: in.Attestation.Set, Attestation: in.Attestation.Value,
		ScanPublic: in.ScanPublic, ScanPrivate: in.ScanPrivate, PublicWithoutScan: in.PublicWithoutScan,
		MalwareAction: in.MalwareAction, OversizeAction: in.OversizeAction,
		AllowedContentTypes: in.AllowedContentTypes, BlockedContentTypes: in.BlockedContentTypes,
		SetMaxObjectBytes: in.MaxObjectBytes.Set, MaxObjectBytes: in.MaxObjectBytes.Value, RetentionDays: in.RetentionDays,
	}, err
}

func (s *Server) updateModerationPolicy(rq *transport.Request) error {
	change, err := decodePolicyChange(rq)
	if err != nil {
		return err
	}
	updated, err := s.Policy.Update(rq.Context(), change)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, updated)
}

func (s *Server) dryRunModerationPolicy(rq *transport.Request) error {
	change, err := decodePolicyChange(rq)
	if err != nil {
		return err
	}
	if err := s.slowDryRuns(rq); err != nil {
		return err
	}
	closed, err := s.Buckets.ClosedAttachments(rq.Context())
	if err != nil {
		return err
	}
	result, err := s.Policy.DryRun(rq.Context(), change, closed)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, result)
}

func (s *Server) listScanners(rq *transport.Request) error {
	return rq.JSON(http.StatusOK, paging.Whole(s.Scans.Status(rq.Context())))
}

func (s *Server) listSuspensions(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.Cases.Suspensions(rq.Context(), page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) liftSuspension(rq *transport.Request) error {
	expected, err := time.Parse(time.RFC3339Nano, rq.URL.Query().Get("expected_created_at"))
	if err != nil {
		return problem.InvalidField("expected_created_at", "must be the created_at of the suspension you want to lift")
	}
	if err := s.Cases.LiftSuspension(rq.Context(), rq.PathValue("organization_id"), expected); err != nil {
		return err
	}
	return rq.NoContent()
}
