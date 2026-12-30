package httpapi

import (
	"context"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/apikeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/signing"
)

func (s *Server) locate(rq *transport.Request) (objects.Location, error) {
	return s.Objects.Locate(rq.Context(), rq.Grant.BucketID)
}

func (s *Server) listObjects(rq *transport.Request) error {
	page, err := rq.PageUpTo(100, 1000)
	if err != nil {
		return err
	}
	loc, err := s.locate(rq)
	if err != nil {
		return err
	}
	q := rq.URL.Query()
	list, err := s.Objects.List(rq.Context(), loc, objects.ListOptions{Prefix: q.Get("prefix"), Delimiter: q.Get("delimiter"), Page: page})
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) listRestrictedObjects(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.Objects.Restricted(rq.Context(), rq.Grant.OrgID, rq.Grant.ProjectID, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) object(rq *transport.Request) (objects.Object, error) {
	loc, err := s.locate(rq)
	if err != nil {
		return objects.Object{}, err
	}
	return s.Objects.Get(rq.Context(), loc, rq.URL.Query().Get("key"))
}

func (s *Server) getObjectMetadata(rq *transport.Request) error {
	object, err := s.object(rq)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, object)
}

func (s *Server) updateObjectMetadata(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		ContentType  *string                    `json:"content_type"`
		CacheControl transport.Optional[string] `json:"cache_control"`
		Metadata     map[string]string          `json:"metadata"`
	}](rq)
	if err != nil {
		return err
	}
	loc, err := s.locate(rq)
	if err != nil {
		return err
	}
	object, err := s.Objects.Update(rq.Context(), loc, rq.URL.Query().Get("key"), objects.Change{
		ContentType: in.ContentType, SetCacheControl: in.CacheControl.Set, CacheControl: in.CacheControl.Value, Metadata: in.Metadata,
	})
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, object)
}

func (s *Server) deleteObject(rq *transport.Request) error {
	loc, err := s.locate(rq)
	if err != nil {
		return err
	}
	if err := s.Objects.Delete(rq.Context(), loc, rq.URL.Query().Get("key")); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) downloadObject(rq *transport.Request) error {
	object, err := s.object(rq)
	if err != nil {
		return err
	}
	return s.serveObject(rq.W, rq.Request, object, policy.Members, attachment, "private, no-cache")
}

func (s *Server) uploadObject(rq *transport.Request) error {
	loc, err := s.locate(rq)
	if err != nil {
		return err
	}
	object, created, err := s.receiveObject(rq, loc, objects.Upload{Key: rq.URL.Query().Get("key"), Sender: objects.Sender{StillAllowed: rq.StillAllowed}})
	if err != nil {
		return err
	}
	if created {
		return rq.JSON(http.StatusCreated, object)
	}
	return rq.JSON(http.StatusOK, object)
}

func (s *Server) receiveObject(rq *transport.Request, loc objects.Location, u objects.Upload) (object objects.Object, created bool, err error) {
	if u.SHA256, err = expectedChecksum(rq); err != nil {
		return objects.Object{}, false, err
	}
	if u.Condition, err = createCondition(rq); err != nil {
		return objects.Object{}, false, err
	}
	u.Body, u.Length, u.ContentType = rq.Stream(), rq.ContentLength, rq.Header.Get("Content-Type")
	return s.Objects.Put(rq.Context(), loc, u)
}

func createCondition(rq *transport.Request) (objects.Condition, error) {
	match := rq.Header.Get("If-None-Match")
	if match != "" && match != "*" {
		return objects.Condition{}, problem.InvalidField("If-None-Match", "only * is supported for uploads")
	}
	return objects.Condition{CreateOnly: match == "*"}, nil
}

func expectedChecksum(rq *transport.Request) ([]byte, error) {
	raw := rq.Header.Get("X-Checksum-Sha256")
	if raw == "" {
		return nil, nil
	}
	sum, err := hex.DecodeString(raw)
	if err != nil || len(sum) != 32 {
		return nil, problem.InvalidField("X-Checksum-Sha256", "must be 64 hexadecimal characters")
	}
	return sum, nil
}

type presigned struct {
	URL       string            `json:"url"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	ExpiresAt time.Time         `json:"expires_at"`
}

var signedMethods = map[string]authz.Set{http.MethodGet: {authz.ObjectRead, authz.SharesCreate}, http.MethodPut: {authz.ObjectWrite}}

func (s *Server) presignObject(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Method           string `json:"method"`
		Key              string `json:"key"`
		ExpiresInSeconds int64  `json:"expires_in_seconds"`
		ContentType      string `json:"content_type"`
		MaxSizeBytes     int64  `json:"max_size_bytes"`
	}](rq)
	if err != nil {
		return err
	}
	needed := signedMethods[in.Method]
	switch {
	case needed == nil:
		return problem.InvalidField("method", "must be GET or PUT")
	case in.ExpiresInSeconds < 1 || in.ExpiresInSeconds > int64(signing.MaxLifetime/time.Second):
		return problem.InvalidField("expires_in_seconds", "must be from 1 to 604800")
	case in.Method == http.MethodGet && (in.ContentType != "" || in.MaxSizeBytes != 0):
		return problem.InvalidField("method", "content_type and max_size_bytes only apply to PUT")
	case in.MaxSizeBytes < 0 || len(in.ContentType) > 255:
		return problem.InvalidField("max_size_bytes", "or content_type is out of range")
	}
	check := objects.CheckKey
	if in.Method == http.MethodGet {
		check = objects.CheckStoredKey
	}
	if reason := check(in.Key); reason != "" {
		return problem.InvalidField("key", reason)
	}
	for _, permission := range needed {
		if err := rq.Grant.Require(permission); err != nil {
			return err
		}
	}
	loc, err := s.locate(rq)
	if err != nil {
		return err
	}
	lifetime := time.Duration(in.ExpiresInSeconds) * time.Second
	if err := s.checkPresigned(rq.Context(), loc, in.Method, lifetime); err != nil {
		return err
	}
	if in.Method == http.MethodGet {
		if err = s.Objects.PrepareLink(rq.Context(), loc, in.Key); err == nil {
			err = s.Shares.CheckUnprotected(rq.Context(), loc.BucketID, in.Key)
		}
	} else {
		err = loc.CheckWritable()
	}
	if err != nil {
		return err
	}
	claims := signing.Claims{
		Method: in.Method, BucketID: loc.BucketID, Key: in.Key, ContentType: in.ContentType, MaxSize: in.MaxSizeBytes,
		ExpiresAt: time.Now().Add(lifetime),
	}
	if key := rq.Principal.APIKey; key != nil {
		claims.Signer = key.PublicID
		if key.ExpiresAt != nil && key.ExpiresAt.Before(claims.ExpiresAt) {
			claims.ExpiresAt = *key.ExpiresAt
		}
	}
	claims.ExpiresAt = claims.ExpiresAt.Truncate(time.Second)
	if err := s.Objects.RecordPresign(rq.Context(), loc, in.Method, in.Key, claims.ExpiresAt); err != nil {
		return err
	}
	out := presigned{
		URL:    s.signedURL(claims),
		Method: in.Method, Headers: map[string]string{}, ExpiresAt: claims.ExpiresAt,
	}
	if in.ContentType != "" {
		out.Headers["Content-Type"] = in.ContentType
	}
	return rq.JSON(http.StatusOK, out)
}

func (s *Server) checkSigner(ctx context.Context, loc objects.Location, claims signing.Claims) (*authz.APIKeyPrincipal, error) {
	if claims.Signer == "" {
		return nil, nil
	}
	revoked := problem.Forbidden("signature_revoked", "The key that made this link was revoked, has ended or may no longer use this file.")
	signer, err := s.APIKeys.Signer(ctx, claims.Signer)
	if errors.Is(err, apikeys.ErrInvalid) {
		return nil, revoked
	}
	if err != nil {
		return nil, err
	}
	needed := signedMethods[claims.Method]
	grant, err := s.Authorizer.Authorize(ctx, signer, authz.Target{Org: loc.OrgID, Project: loc.ProjectID, Bucket: loc.BucketID}, needed...)
	if _, refused := errors.AsType[*problem.Error](err); refused || err == nil && !grant.Permissions.Covers(needed) {
		return nil, revoked
	}
	return signer.APIKey, err
}

func (s *Server) checkPresigned(ctx context.Context, loc objects.Location, method string, lifetime time.Duration) error {
	rules, err := s.Buckets.LinkRules(ctx, loc.OrgID, loc.ProjectID, loc.BucketID)
	if err != nil {
		return err
	}
	return rules.CheckPresigned(lifetime, method == http.MethodGet)
}

func (s *Server) signedURL(c signing.Claims) string {
	return buckets.PublicBaseURL(s.cfg.ContentURL.String(), c.BucketID) + objects.EscapeKey(c.Key) + "?" + s.Signer.Query(c).Encode()
}

func (s *Server) listMultipartUploads(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	loc, err := s.locate(rq)
	if err != nil {
		return err
	}
	list, err := s.Objects.ListMultipart(rq.Context(), loc, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) createMultipartUpload(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Key          string            `json:"key"`
		ContentType  string            `json:"content_type"`
		CacheControl *string           `json:"cache_control"`
		Metadata     map[string]string `json:"metadata"`
	}](rq)
	if err != nil {
		return err
	}
	loc, err := s.locate(rq)
	if err != nil {
		return err
	}
	upload, err := s.Objects.CreateMultipart(rq.Context(), loc, objects.NewMultipart{
		Key: in.Key, ContentType: in.ContentType, CacheControl: in.CacheControl, Metadata: in.Metadata,
	})
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, upload)
}

func (s *Server) getMultipartUpload(rq *transport.Request) error {
	loc, err := s.locate(rq)
	if err != nil {
		return err
	}
	detail, err := s.Objects.GetMultipart(rq.Context(), loc, rq.PathValue("upload_id"))
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, detail)
}

func (s *Server) uploadPart(rq *transport.Request) error {
	number, err := strconv.Atoi(rq.PathValue("part_number"))
	if err != nil {
		return problem.InvalidField("part_number", "must be a whole number")
	}
	sha, err := expectedChecksum(rq)
	if err != nil {
		return err
	}
	loc, err := s.locate(rq)
	if err != nil {
		return err
	}
	part, err := s.Objects.PutPart(rq.Context(), loc, rq.PathValue("upload_id"), objects.Part{
		Number: number, Body: rq.Stream(), Length: rq.ContentLength, SHA256: sha, Sender: objects.Sender{StillAllowed: rq.StillAllowed},
	})
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, part)
}

func (s *Server) completeMultipartUpload(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Parts []objects.PartRef `json:"parts"`
	}](rq)
	if err != nil {
		return err
	}
	condition, err := createCondition(rq)
	if err != nil {
		return err
	}
	loc, err := s.locate(rq)
	if err != nil {
		return err
	}
	rq.AllowLongResponse()
	object, err := s.Objects.CompleteMultipart(rq.Context(), loc, rq.PathValue("upload_id"), in.Parts, condition, nil)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, object)
}

func (s *Server) abortMultipartUpload(rq *transport.Request) error {
	loc, err := s.locate(rq)
	if err != nil {
		return err
	}
	if err := s.Objects.AbortMultipart(rq.Context(), loc, rq.PathValue("upload_id")); err != nil {
		return err
	}
	return rq.NoContent()
}
