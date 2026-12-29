package s3api

import (
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/apikeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/attached"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/fault"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/sigv4"
	"github.com/LunarLabsLLC/Parcel/backend/internal/shares"
)

const (
	Region = "us-east-1"

	PatternPrefix = "S3 "
)

type API struct {
	Keys       *apikeys.Service
	Authorizer *authz.Authorizer
	Buckets    *buckets.Service
	Objects    *objects.Service
	Shares     *shares.Service
	Policy     *policy.Store
	Hosts      []string
	Log        *slog.Logger
}

func (a *API) bucketOf(host string) (bucket string, owned bool) {
	for _, own := range a.Hosts {
		if host == own {
			return "", true
		}
		if bucket, found := strings.CutSuffix(host, "."+own); found {
			return bucket, true
		}
	}
	return "", false
}

func (a *API) Owns(host string) bool {
	_, owned := a.bucketOf(host)
	return owned
}

type call struct {
	*transport.Request
	api    *API
	op     *operation
	claim  *sigv4.Claim
	bucket string
	key    string
	loc    objects.Location
}

func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Amz-Request-Id", reqctx.From(r.Context()).RequestID)
	h.Set("Cdn-Cache-Control", "no-store")
	h.Set("Content-Security-Policy", "sandbox; default-src 'none'")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	c := &call{Request: &transport.Request{Request: r, W: w}, api: a}
	var found bool
	if c.bucket, _ = a.bucketOf(strings.ToLower(r.Host)); c.bucket != "" {
		c.key = strings.TrimPrefix(r.URL.Path, "/")
	} else {
		c.bucket, c.key, _ = strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	}
	c.op, found = selectOperation(c)
	r.Pattern = PatternPrefix + c.op.name
	if err := c.serve(found); err != nil {
		c.fail(err)
	}
}

func (c *call) serve(known bool) error {
	r := c.Request.Request
	claim, err := sigv4.Read(r, Region, time.Now())
	if err != nil {
		return err
	}
	principal, err := c.authenticate(claim.KeyID, func(secret string) error { return claim.Verify(r, secret) })
	if err != nil {
		return err
	}
	c.claim, c.Principal = claim, principal
	c.Request.Request = r.WithContext(authz.WithPrincipal(r.Context(), principal))
	if err := c.adoptPresignedHeaders(); err != nil {
		return err
	}
	if !known {
		return fault.NotImplemented("This server does not implement this S3 operation.")
	}
	if err := c.checkSupported(); err != nil {
		return err
	}
	if c.bucket == "" {
		key := principal.APIKey
		c.Grant, err = c.api.Authorizer.Authorize(c.Context(), principal, authz.Target{Org: key.OrgID, Project: key.ProjectID, Bucket: key.BucketID}, c.op.needs...)
	} else {
		c.loc, c.Grant, err = c.locate(c.bucket, c.op.needs)
		if err == nil {
			err = c.checkLimits()
		}
	}
	if err == nil && claim.Presigned {
		err = c.checkPresigned(c.loc, c.Grant, c.op.reads())
	}
	if err != nil {
		return err
	}
	return c.op.handle(c)
}

func (c *call) authenticate(keyID string, verify func(secret string) error) (authz.Principal, error) {
	principal, err := c.api.Keys.AuthenticateS3(c.Context(), keyID, verify)
	if errors.Is(err, apikeys.ErrInvalid) {
		err = fault.New(http.StatusForbidden, "InvalidAccessKeyId", "This access key is unknown, expired or revoked.")
	}
	return principal, err
}

func (c *call) sender() objects.Sender {
	return objects.Sender{Link: c.claim.Link(), StillAllowed: func() error {
		principal, err := c.authenticate(c.claim.KeyID, func(string) error { return nil })
		if err == nil {
			_, err = c.api.Authorizer.Authorize(c.Context(), principal, authz.Target{Org: c.loc.OrgID, Project: c.loc.ProjectID, Bucket: c.loc.BucketID}, c.op.needs...)
		}
		return noSuchBucket(err)
	}}
}

func (c *call) checkLimits() error {
	if c.op.level == onObject {
		return c.checkPrefix(c.key)
	}
	if !slices.Contains(c.op.queries, "prefix") {
		return nil
	}
	if c.Principal.ServiceAccountID != "" {
		if err := c.Grant.Require(authz.ObjectList); err != nil {
			return err
		}
	}
	return c.checkPrefix(c.claim.Query().Get("prefix"))
}

func (c *call) checkPrefix(key string) error {
	if strings.HasPrefix(key, c.Principal.APIKey.Prefix) {
		return nil
	}
	return fault.Denied("This access key works only for keys that begin with " + strconv.Quote(c.Principal.APIKey.Prefix) + ".")
}

func (c *call) checkPresigned(loc objects.Location, grant authz.Grant, reads bool) error {
	if reads || c.op.lists {
		if err := c.api.Policy.LinksOpen(c.Context()); err != nil {
			return err
		}
	}
	if reads {
		if err := grant.RequireOfRole(authz.SharesCreate); err != nil {
			return err
		}
	}
	rules, err := c.api.Buckets.LinkRules(c.Context(), grant.OrgID, grant.ProjectID, grant.BucketID)
	if err != nil {
		return err
	}
	if err := rules.CheckPresigned(c.claim.Lifetime, reads); err != nil {
		return err
	}
	return loc.CheckShareable()
}

func (c *call) checkUnprotected(loc objects.Location, key string) error {
	if !c.claim.Presigned {
		return nil
	}
	return c.api.Shares.CheckUnprotected(c.Context(), loc.BucketID, key)
}

func (c *call) locate(bucket string, needs authz.Set) (objects.Location, authz.Grant, error) {
	target, err := c.api.Buckets.Named(c.Context(), c.Principal.APIKey.OrgID, bucket)
	if err != nil {
		return objects.Location{}, authz.Grant{}, noSuchBucket(err)
	}
	grant, err := c.api.Authorizer.Authorize(c.Context(), c.Principal, target, needs...)
	if err != nil {
		return objects.Location{}, authz.Grant{}, noSuchBucket(err)
	}
	loc, err := c.api.Objects.Locate(c.Context(), grant.BucketID)
	if err == nil && loc.Attached && c.Header.Get(attached.Marker) != "" {
		err = fault.Denied("An attached bucket cannot be attached again. Attach the storage behind it.")
	}
	return loc, grant, noSuchBucket(err)
}

func noSuchBucket(err error) error {
	if errors.Is(err, problem.NotFound("bucket")) {
		return fault.New(http.StatusNotFound, "NoSuchBucket", "This bucket does not exist or this access key cannot reach it.")
	}
	return err
}

func (c *call) adoptPresignedHeaders() error {
	query := c.claim.Query()
	for name, values := range query {
		if !strings.HasPrefix(strings.ToLower(name), "x-amz-") {
			continue
		}
		if c.claim.Presigned && !slices.Contains(sigv4.QueryParameters, name) {
			if len(values) != 1 || c.Header.Get(name) != "" {
				return fault.Invalid("The request sets " + strconv.Quote(name) + " more than once.")
			}
			c.Header.Set(name, values[0])
		}
		if c.claim.Presigned {
			delete(query, name)
		}
	}
	return nil
}
