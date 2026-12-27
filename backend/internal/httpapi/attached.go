package httpapi

import (
	"net/http"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/attached"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

func (s *Server) slowAttachments(rq *transport.Request) error {
	if _, ok := s.attachments.Allow(rq.Grant.OrgID, time.Now()); !ok {
		return problem.New(http.StatusTooManyRequests, "rate_limited", "Too many connection attempts to attached storage. Wait a minute and try again.")
	}
	return nil
}

func (s *Server) attachBucket(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name      string `json:"name"`
		Endpoint  string `json:"endpoint"`
		Region    string `json:"region"`
		Bucket    string `json:"bucket"`
		Prefix    string `json:"prefix"`
		PathStyle *bool  `json:"path_style"`
		attached.Credentials
	}](rq)
	if err != nil {
		return err
	}
	if err := s.slowAttachments(rq); err != nil {
		return err
	}
	bucket, err := s.Attached.Attach(rq.Context(), rq.Grant, rq.Principal.UserID, in.Name, attached.Source{
		Endpoint: in.Endpoint, Region: in.Region, Bucket: in.Bucket, Prefix: in.Prefix, PathStyle: in.PathStyle == nil || *in.PathStyle,
	}, in.Credentials)
	return answerBucket(rq, http.StatusCreated, bucket, err)
}

func (s *Server) reconnectBucket(rq *transport.Request) error {
	in, err := transport.Decode[attached.Credentials](rq)
	if err != nil {
		return err
	}
	if err := s.slowAttachments(rq); err != nil {
		return err
	}
	bucket, err := s.Attached.SetCredentials(rq.Context(), rq.Grant, in)
	return answerBucket(rq, http.StatusOK, bucket, err)
}

func (s *Server) syncBucket(rq *transport.Request) error {
	if err := s.slowAttachments(rq); err != nil {
		return err
	}
	bucket, err := s.Attached.RequestSync(rq.Context(), rq.Grant)
	return answerBucket(rq, http.StatusAccepted, bucket, err)
}

func answerBucket(rq *transport.Request, status int, bucket buckets.Bucket, err error) error {
	if err != nil {
		return err
	}
	return rq.JSON(status, bucket)
}
