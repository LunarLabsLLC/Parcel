package s3api

import (
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/fault"
)

const (
	namespace = "http://s3.amazonaws.com/doc/2006-03-01/"
	xmlType   = "application/xml"

	timeFormat = "2006-01-02T15:04:05.000Z"
)

var keepAlive = 10 * time.Second

func stamp(t time.Time) string {
	return t.UTC().Format(timeFormat)
}

func (c *call) reply(body any) error {
	raw, err := xml.Marshal(body)
	if err != nil {
		return err
	}
	c.W.Header().Set("Content-Type", xmlType)
	c.W.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(c.W, xml.Header)
	_, _ = c.W.Write(raw)
	return nil
}

func (c *call) replyWhenDone(work func() (any, error)) error {
	c.AllowLongResponse()
	started := false
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		ticker := time.NewTicker(keepAlive)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
			}
			filler := " "
			if !started {
				started, filler = true, xml.Header
				c.W.Header().Set("Content-Type", xmlType)
				c.W.WriteHeader(http.StatusOK)
			}
			_, _ = io.WriteString(c.W, filler)
			_ = http.NewResponseController(c.W).Flush()
		}
	}()
	body, err := func() (any, error) {
		defer func() {
			close(stop)
			<-stopped
		}()
		return work()
	}()
	if !started {
		if err != nil {
			return err
		}
		return c.reply(body)
	}
	if err != nil {
		body = c.describe(c.explain(err))
	}
	raw, err := xml.Marshal(body)
	if err != nil {
		return err
	}
	_, _ = c.W.Write(raw)
	return nil
}

type errorBody struct {
	XMLName   xml.Name `xml:"Error"`
	Code      string   `xml:"Code"`
	Message   string   `xml:"Message"`
	Region    string   `xml:"Region,omitempty"`
	Resource  string   `xml:"Resource"`
	RequestID string   `xml:"RequestId"`
}

func (c *call) describe(f *fault.Fault) errorBody {
	return errorBody{Code: f.Code, Message: f.Message, Region: f.Region, Resource: c.URL.Path, RequestID: reqctx.From(c.Context()).RequestID}
}

func (c *call) fail(err error) {
	f := c.explain(err)
	raw, err := xml.Marshal(c.describe(f))
	if err != nil {
		raw = nil
	}
	c.W.Header().Set("Content-Type", xmlType)
	c.W.WriteHeader(f.Status)
	if c.Method != http.MethodHead {
		_, _ = io.WriteString(c.W, xml.Header)
		_, _ = c.W.Write(raw)
	}
}

func (a *API) SlowDown(w http.ResponseWriter, r *http.Request) {
	r.Pattern = PatternPrefix + "SlowDown"
	c := &call{Request: &transport.Request{Request: r, W: w}, api: a, op: &operation{}}
	c.fail(fault.New(http.StatusServiceUnavailable, "SlowDown", "Reduce your request rate."))
}

var faults = map[string]struct {
	status int
	code   string
}{
	"object_exists":            {http.StatusPreconditionFailed, "PreconditionFailed"},
	"etag_mismatch":            {http.StatusPreconditionFailed, "PreconditionFailed"},
	"awaiting_scan":            {http.StatusServiceUnavailable, "ServiceUnavailable"},
	"object_changed":           {http.StatusServiceUnavailable, "ServiceUnavailable"},
	"attachment_unavailable":   {http.StatusServiceUnavailable, "ServiceUnavailable"},
	"bucket_read_only":         {http.StatusForbidden, "AccessDenied"},
	"quota_exceeded":           {http.StatusForbidden, "QuotaExceeded"},
	"storage_full":             {http.StatusInsufficientStorage, "StorageFull"},
	"upload_too_large":         {http.StatusBadRequest, "EntityTooLarge"},
	"object_too_large":         {http.StatusBadRequest, "EntityTooLarge"},
	"upload_interrupted":       {http.StatusBadRequest, "IncompleteBody"},
	"upload_timeout":           {http.StatusBadRequest, "RequestTimeout"},
	"too_many_uploads":         {http.StatusServiceUnavailable, "SlowDown"},
	"part_in_progress":         {http.StatusServiceUnavailable, "SlowDown"},
	"length_required":          {http.StatusLengthRequired, "MissingContentLength"},
	"content_type_not_allowed": {http.StatusBadRequest, "InvalidArgument"},
	"validation_failed":        {http.StatusBadRequest, "InvalidArgument"},
	"invalid_text":             {http.StatusBadRequest, "InvalidArgument"},
	"share_policy_violation":   {http.StatusForbidden, "AccessDenied"},
	"parts_changed":            {http.StatusConflict, "OperationAborted"},

	"object_quota_exceeded":              {http.StatusForbidden, "QuotaExceeded"},
	"project_quota_exceeded":             {http.StatusForbidden, "QuotaExceeded"},
	"project_object_quota_exceeded":      {http.StatusForbidden, "QuotaExceeded"},
	"organization_quota_exceeded":        {http.StatusForbidden, "QuotaExceeded"},
	"organization_object_quota_exceeded": {http.StatusForbidden, "QuotaExceeded"},
}

func (c *call) explain(err error) *fault.Fault {
	if f, ok := errors.AsType[*fault.Fault](err); ok {
		return f
	}
	log := c.api.Log.With("request_id", reqctx.From(c.Context()).RequestID)
	return c.translate(transport.Explain(c.Request.Request, log, err))
}

func (c *call) translate(p *problem.Error) *fault.Fault {
	message := p.Detail
	for _, field := range p.Fields {
		message += " " + field.Field + " " + strings.TrimSuffix(field.Detail, ".") + "."
	}
	if known, ok := faults[p.Code]; ok {
		return fault.New(known.status, known.code, message)
	}
	switch p.Status {
	case http.StatusNotFound:
		switch {
		case c.op.level == onService:
			return fault.Denied("The creator of this access key no longer has access to the organization.")
		case c.op.level == onBucket:
			return fault.New(p.Status, "NoSuchBucket", "The specified bucket does not exist.")
		case slices.Contains(c.op.selectors, "uploadId"):
			return fault.New(p.Status, "NoSuchUpload", "This upload does not exist. It may have been completed, aborted or expired.")
		}
		return fault.New(p.Status, "NoSuchKey", "The specified key does not exist.")
	case http.StatusForbidden, http.StatusUnauthorized:
		return fault.Denied(message)
	}
	return fault.New(http.StatusInternalServerError, "InternalError", message)
}

var objectHeaders = []string{"Cache-Control", "Content-Disposition", "Content-Length", "Etag", "Last-Modified", "Repr-Digest"}

type statusWriter struct {
	http.ResponseWriter
	call     *call
	replaced bool
}

func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *statusWriter) WriteHeader(status int) {
	switch status {
	case http.StatusPreconditionFailed:
		w.replace(fault.New(status, "PreconditionFailed", "The object does not meet the conditions of this request."))
	case http.StatusRequestedRangeNotSatisfiable:
		w.replace(fault.New(status, "InvalidRange", "The requested range is outside of the object."))
	default:
		w.ResponseWriter.WriteHeader(status)
	}
}

func (w *statusWriter) replace(f *fault.Fault) {
	w.replaced = true
	for name := range w.Header() {
		if strings.HasPrefix(name, metadata) || strings.HasPrefix(name, "X-Amz-Checksum-") || slices.Contains(objectHeaders, name) {
			w.Header().Del(name)
		}
	}
	w.call.fail(f)
}

func (w *statusWriter) Write(p []byte) (int, error) {
	if w.replaced {
		return len(p), nil
	}
	return w.ResponseWriter.Write(p)
}
