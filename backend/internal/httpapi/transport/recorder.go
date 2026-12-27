package transport

import (
	"net/http"
	"time"
)

type Recorder struct {
	http.ResponseWriter
	Status  int
	Bytes   int64
	Capture bool
	Body    []byte
}

func (r *Recorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func (r *Recorder) WriteHeader(status int) {
	if r.Status == 0 {
		r.Status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *Recorder) Write(p []byte) (int, error) {
	if r.Status == 0 {
		r.Status = http.StatusOK
	}
	if r.Capture {
		r.Body = append(r.Body, p...)
	}
	n, err := r.ResponseWriter.Write(p)
	r.Bytes += int64(n)
	return n, err
}

type IdleWriter struct {
	http.ResponseWriter
}

func (w IdleWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w IdleWriter) Write(p []byte) (int, error) {
	_ = http.NewResponseController(w.ResponseWriter).SetWriteDeadline(time.Now().Add(idleTransfer))
	return w.ResponseWriter.Write(p)
}
