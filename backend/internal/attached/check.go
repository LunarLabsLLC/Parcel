package attached

import (
	"context"
	"errors"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

type Check struct {
	Name   string  `json:"name"`
	Result string  `json:"result"`
	Reason *reason `json:"reason"`
	Detail *string `json:"detail"`
}

const testAction = "bucket.attach_test"

var steps = [...]string{"reach_endpoint", "list_bucket", "read_object"}

func (s *Service) Test(ctx context.Context, grant authz.Grant, source Source, credentials Credentials) ([]Check, error) {
	if err := s.checkInput(&source, credentials); err != nil {
		return nil, err
	}
	passed, refusal, err := s.try(ctx, grant, testAction, source, credentials)
	if err != nil {
		return nil, err
	}
	checks := make([]Check, len(steps))
	for i, name := range steps {
		checks[i] = Check{Name: name, Result: "not_run"}
		if i < passed {
			checks[i].Result = "passed"
		}
	}
	if refusal != "" {
		detail := explanations[refusal]
		checks[passed] = Check{Name: steps[passed], Result: "failed", Reason: &refusal, Detail: &detail}
	}
	return checks, nil
}

func (s *Service) try(ctx context.Context, grant authz.Grant, action string, source Source, credentials Credentials) (passed int, refusal reason, err error) {
	select {
	case s.probes <- struct{}{}:
		defer func() { <-s.probes }()
	default:
		return 0, "", problem.New(http.StatusTooManyRequests, "rate_limited", "This instance is testing other connections right now. Try again in a minute.")
	}
	passed, refusal = s.ask(ctx, source, credentials)
	result := "passed"
	if refusal != "" {
		s.log.WarnContext(ctx, "attached storage was refused", "organization_id", grant.OrgID, "endpoint", source.Endpoint, "action", action, "reason", refusal)
		refusal = refusal.public()
		result = string(refusal)
	} else if action != testAction {
		return passed, "", nil
	}
	resource := audit.Resource{Type: "bucket", Name: source.Bucket}
	if grant.BucketID != "" {
		resource.ID = &grant.BucketID
	}
	return passed, refusal, database.InTx(context.WithoutCancel(ctx), s.pool, func(tx pgx.Tx) error {
		return audit.Record(ctx, tx, audit.Entry{
			Action: action, OrgID: grant.OrgID, ProjectID: grant.ProjectID, Resource: resource, Metadata: map[string]any{"endpoint": source.Endpoint, "result": result},
		})
	})
}

func (s *Service) ask(ctx context.Context, source Source, credentials Credentials) (passed int, refusal reason) {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	from, err := s.connect(source, credentials)
	var out *s3.ListObjectsV2Output
	if err == nil {
		out, err = from.list(ctx, query{limit: 1})
	}
	var first file
	if err == nil && len(out.Contents) > 0 {
		first, err = from.decode(out, out.Contents[0])
	}
	if err != nil {
		if refusal = reasonOf(err); refusal.public() == unavailable {
			return 0, refusal
		}
		return 1, refusal
	}
	if len(out.Contents) == 0 {
		return 2, ""
	}
	content, err := from.GetObject(ctx, &s3.GetObjectInput{Bucket: &source.Bucket, Key: aws.String(source.Prefix + first.key)})
	if _, archived := errors.AsType[*types.InvalidObjectState](err); archived {
		return 2, ""
	}
	if changedAtSource(err) {
		return 2, unexpected
	}
	if err != nil {
		if refusal = reasonOf(err); refusal == accessDenied {
			refusal = readRefused
		}
		return 2, refusal
	}
	defer content.Body.Close()
	if !first.same(fileOf(content.ETag, content.ContentLength, content.LastModified)) {
		return 2, unexpected
	}
	return 3, ""
}
