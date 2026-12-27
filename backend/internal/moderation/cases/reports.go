package cases

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

const CategoryCopyright = "copyright"

var reportCategories = []string{"child_safety", "malware", "phishing", CategoryCopyright, "personal_data", "illegal", "other"}

type Report struct {
	ID                 string    `json:"id"`
	Category           string    `json:"category"`
	Description        string    `json:"description"`
	ReporterName       *string   `json:"reporter_name"`
	ReporterEmail      *string   `json:"reporter_email"`
	CopyrightWork      *string   `json:"copyright_work"`
	CopyrightSignature *string   `json:"copyright_signature"`
	CreatedAt          time.Time `json:"created_at"`
}

type Receipt struct {
	Reference  string    `json:"reference"`
	ReceivedAt time.Time `json:"received_at"`
}

type NewReport struct {
	BucketID         string
	Key              string
	ObjectID         string
	Report           Report
	GoodFaith        bool
	CopyrightAllowed bool
}

func (n *NewReport) Check() error {
	var fields validate.Fields
	r := &n.Report
	if n.BucketID == "" {
		fields.Add("url", "must be the full link of a file on this instance")
	}
	if !slices.Contains(reportCategories, r.Category) {
		fields.Add("category", "must be one of "+strings.Join(reportCategories, ", "))
	}
	r.Description = text(&fields, "description", r.Description, 10, 5000)
	if r.Category == CategoryCopyright {
		for _, required := range []**string{&r.ReporterName, &r.ReporterEmail, &r.CopyrightWork, &r.CopyrightSignature} {
			if *required == nil {
				*required = new(string)
			}
		}
		if !n.CopyrightAllowed {
			fields.Add("copyright_authorized", "must be true: confirm that you own the right or may act for its owner")
		}
	} else if r.CopyrightWork != nil || r.CopyrightSignature != nil || n.CopyrightAllowed {
		fields.Add("copyright", "only applies to copyright reports")
	}
	if r.CopyrightWork != nil {
		*r.CopyrightWork = text(&fields, "copyright_work", *r.CopyrightWork, 1, maxNote)
	}
	if r.CopyrightSignature != nil {
		*r.CopyrightSignature = fields.Name("copyright_signature", *r.CopyrightSignature)
	}
	if r.ReporterName != nil {
		*r.ReporterName = fields.Name("reporter_name", *r.ReporterName)
	}
	if r.ReporterEmail != nil {
		*r.ReporterEmail = fields.Email("reporter_email", *r.ReporterEmail)
	}
	if !n.GoodFaith {
		fields.Add("good_faith", "must be true: confirm that the report is accurate and complete as far as you know")
	}
	return fields.Err()
}

func (s *Service) Report(ctx context.Context, n NewReport) (Receipt, error) {
	if err := n.Check(); err != nil {
		return Receipt{}, err
	}
	ctx = reqctx.With(ctx, reqctx.Info{RequestID: reqctx.From(ctx).RequestID})
	var receipt Receipt
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := buckets.Lock(ctx, tx, n.BucketID); err != nil && !errors.Is(err, problem.NotFound("bucket")) {
			return err
		}
		caseID, err := Open(ctx, tx, Opening{BucketID: n.BucketID, Key: n.Key, ObjectID: n.ObjectID, Category: n.Report.Category, Source: SourceReport})
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO abuse_reports (case_id, category, description, reporter_name, reporter_email, copyright_work, copyright_signature)
			VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id::text, created_at`,
			caseID, n.Report.Category, n.Report.Description, n.Report.ReporterName, n.Report.ReporterEmail,
			n.Report.CopyrightWork, n.Report.CopyrightSignature).Scan(&receipt.Reference, &receipt.ReceivedAt); err != nil {
			return fmt.Errorf("store abuse report: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			Action: "moderation.report", Actor: &audit.Actor{Type: "system", Name: "Abuse report form"},
			Resource: audit.Resource{Type: "moderation_case", ID: &caseID, Name: n.Key},
			Metadata: map[string]any{"category": n.Report.Category, "report_id": receipt.Reference},
		})
	})
	return receipt, err
}

func (s *Service) reports(ctx context.Context, caseID string) ([]Report, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, category, description, reporter_name, reporter_email, copyright_work, copyright_signature, created_at
		FROM abuse_reports WHERE case_id = $1 ORDER BY created_at DESC, id DESC LIMIT $2`, caseID, detailReports)
	if err != nil {
		return nil, fmt.Errorf("list abuse reports: %w", err)
	}
	reports, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Report])
	if err != nil {
		return nil, fmt.Errorf("read abuse reports: %w", err)
	}
	return reports, nil
}
