package transport

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
)

const (
	MaxJSONBytes = 2 << 20
	idleTransfer = time.Minute
	longResponse = 30 * time.Minute
)

type Request struct {
	*http.Request
	W         http.ResponseWriter
	Principal authz.Principal
	Grant     authz.Grant

	StillAllowed func() error
}

type Handler func(rq *Request) error

func (rq *Request) JSON(status int, body any) error {
	WriteJSON(rq.W, status, body)
	return nil
}

func (rq *Request) NoContent() error {
	rq.W.WriteHeader(http.StatusNoContent)
	return nil
}

func (rq *Request) Page() (paging.Page, error) {
	return rq.PageUpTo(50, 200)
}

func (rq *Request) PageUpTo(fallback, most int) (paging.Page, error) {
	q := rq.URL.Query()
	page := paging.Page{Limit: fallback, Cursor: q.Get("cursor")}
	if raw := q.Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > most {
			return page, problem.InvalidField("limit", "must be a whole number from 1 to "+strconv.Itoa(most))
		}
		page.Limit = limit
	}
	return page, nil
}

func (rq *Request) AllowLongResponse() {
	_ = http.NewResponseController(rq.W).SetWriteDeadline(time.Now().Add(longResponse))
}

func (rq *Request) Stream() io.Reader {
	return &idleReader{source: Sent{rq.Body}, w: rq.W, controller: http.NewResponseController(rq.W)}
}

type Sent struct{ io.Reader }

func (s Sent) Read(p []byte) (int, error) {
	n, err := s.Reader.Read(p)
	if errors.Is(err, io.ErrUnexpectedEOF) {
		err = problem.New(http.StatusBadRequest, "upload_interrupted", "The upload ended before all bytes arrived.")
	}
	return n, err
}

type idleReader struct {
	source     io.Reader
	w          http.ResponseWriter
	controller *http.ResponseController
}

func (r *idleReader) Read(p []byte) (int, error) {
	now := time.Now()
	if err := errors.Join(r.controller.SetReadDeadline(now.Add(idleTransfer)), r.controller.SetWriteDeadline(now.Add(longResponse))); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return 0, err
	}
	n, err := r.source.Read(p)
	if errors.Is(err, os.ErrDeadlineExceeded) {
		r.w.Header().Set("Connection", "close")
		err = problem.New(http.StatusRequestTimeout, "upload_timeout", "Nothing arrived for a minute. Check the connection and send it again.")
	}
	return n, err
}

func Decode[T any](rq *Request) (T, error) {
	var out T
	if mediaType, _, err := mime.ParseMediaType(rq.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		return out, problem.New(http.StatusUnsupportedMediaType, "unsupported_media_type", "Send application/json.")
	}
	decoder := json.NewDecoder(http.MaxBytesReader(rq.W, rq.Body, MaxJSONBytes))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&out)
	if err == nil {
		if _, trailing := decoder.Token(); trailing != io.EOF {
			err = errors.New("unexpected data after the JSON value")
		}
	}
	if err == nil {
		return out, nil
	}
	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
		return out, problem.New(http.StatusRequestEntityTooLarge, "body_too_large", "The JSON body is too large.")
	}
	if wrongType, ok := errors.AsType[*json.UnmarshalTypeError](err); ok && wrongType.Field != "" {
		return out, problem.InvalidField(wrongType.Field, "has the wrong type")
	}
	if invalid, ok := errors.AsType[*problem.Error](err); ok {
		return out, invalid
	}
	return out, problem.New(http.StatusBadRequest, "malformed_json", "The body is not valid JSON for this operation: "+err.Error())
}

type Optional[T any] struct {
	Set   bool
	Value *T
}

func (o *Optional[T]) UnmarshalJSON(raw []byte) error {
	o.Set = true
	return json.Unmarshal(raw, &o.Value)
}

func (o Optional[T]) Into(target **T) {
	if o.Set {
		*target = o.Value
	}
}

func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

type problemBody struct {
	Title     string          `json:"title"`
	Status    int             `json:"status"`
	Code      string          `json:"code"`
	Detail    string          `json:"detail,omitempty"`
	RequestID string          `json:"request_id"`
	Errors    []problem.Field `json:"errors,omitempty"`
	Notice    *string         `json:"notice,omitempty"`

	SignInMaxAge int `json:"sign_in_max_age_minutes,omitempty"`
	problem.Current
}

func WriteProblem(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	p := Explain(r, log, err)
	if p.Status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", `Bearer realm="parcel"`)
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(p.Status)
	if r.Method == http.MethodHead {
		return
	}
	_ = json.NewEncoder(w).Encode(problemBody{
		Title: http.StatusText(p.Status), Status: p.Status, Code: p.Code, Detail: p.Detail,
		RequestID: reqctx.From(r.Context()).RequestID, Errors: p.Fields, Notice: p.Notice, Current: p.Current, SignInMaxAge: p.SignInMaxAge,
	})
}

func Explain(r *http.Request, log *slog.Logger, err error) *problem.Error {
	if p, known := errors.AsType[*problem.Error](err); known {
		return p
	}
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && (pgErr.Code == "22021" || pgErr.Code == "22P05") {
		return problem.New(http.StatusUnprocessableEntity, "invalid_text", "Text must be valid UTF-8 without null characters.")
	}
	if r.Context().Err() != nil {
		log.InfoContext(r.Context(), "client went away", "error", err)
		return problem.New(499, "client_closed_request", "The client closed the connection.")
	}
	log.ErrorContext(r.Context(), "request failed", "error", err)
	return problem.New(http.StatusInternalServerError, "internal_error", "Something went wrong on the server. Quote the request ID when you report this.")
}
