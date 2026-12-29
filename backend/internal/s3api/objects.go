package s3api

import (
	"encoding/base64"
	"encoding/xml"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/checksum"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/fault"
)

const maxDeletes = 1000

func (c *call) audience() policy.Audience {
	if c.claim.Presigned {
		return policy.SignedLink
	}
	return policy.Members
}

func getObject(c *call) error {
	object, err := c.api.Objects.Get(c.Context(), c.loc, c.key)
	if err != nil {
		return err
	}
	body, err := transport.OpenObject(c.W, c.Request.Request, c.api.Objects, object, c.audience())
	if err == nil {
		err = c.checkUnprotected(c.loc, c.key)
	}
	if err != nil {
		return err
	}
	h := c.W.Header()
	for name, value := range object.Metadata {
		h.Set(metadata+name, value)
	}
	if object.CacheControl != nil {
		h.Set("Cache-Control", *object.CacheControl)
	}
	if c.claim.Presigned {
		h.Set("Cache-Control", "private, no-store")
		h.Set("Content-Disposition", transport.ContentDisposition("attachment", object.Key))
	}
	if c.Header.Get("X-Amz-Checksum-Mode") == "ENABLED" && c.Header.Get("Range") == "" {
		if sum := object.ClientChecksum; sum != nil {
			h.Set(checksum.Algorithm(sum.Algorithm).Header(), sum.Value)
			h.Set("X-Amz-Checksum-Type", sum.Type)
		} else if sum := object.RawChecksum(); sum != nil {
			h.Set(checksum.SHA256.Header(), base64.StdEncoding.EncodeToString(sum))
			h.Set("X-Amz-Checksum-Type", fullObject)
		}
	}
	transport.SendObject(&statusWriter{ResponseWriter: c.W, call: c}, c.Request.Request, object, body, c.api.Log)
	return nil
}

func getObjectTagging(c *call) error {
	object, err := c.api.Objects.Get(c.Context(), c.loc, c.key)
	if err == nil && c.claim.Presigned {
		err = c.api.Objects.Permit(c.Context(), object, policy.SignedLink)
	}
	if err == nil {
		err = c.checkUnprotected(c.loc, c.key)
	}
	if err != nil {
		return err
	}
	return c.reply(struct {
		XMLName xml.Name `xml:"http://s3.amazonaws.com/doc/2006-03-01/ Tagging"`
		TagSet  struct{} `xml:"TagSet"`
	}{})
}

func (c *call) writeCondition() (objects.Condition, error) {
	condition := objects.Condition{Match: c.Header.Get("If-Match")}
	if raw := c.Header.Get("If-None-Match"); raw != "" {
		if raw != "*" || condition.Match != "" {
			return condition, fault.NotImplemented("Writes support If-None-Match: * or If-Match with one ETag.")
		}
		condition.CreateOnly = true
	}
	if condition.Match != "" && !strings.HasPrefix(condition.Match, `"`) {
		condition.Match = `"` + condition.Match + `"`
	}
	return condition, nil
}

type attributes struct {
	contentType  string
	cacheControl *string
	metadata     map[string]string
}

func (c *call) attributes() attributes {
	a := attributes{contentType: c.Header.Get("Content-Type"), metadata: map[string]string{}}
	if value := c.Header.Get("Cache-Control"); value != "" {
		a.cacheControl = &value
	}
	for name := range c.Header {
		if key, found := strings.CutPrefix(name, metadata); found {
			a.metadata[strings.ToLower(key)] = c.Header.Get(name)
		}
	}
	return a
}

func (p payload) checksum() *objects.ClientChecksum {
	if p.algorithm == "" {
		return nil
	}
	return &objects.ClientChecksum{Algorithm: string(p.algorithm), Type: fullObject, Value: base64.StdEncoding.EncodeToString(p.sum())}
}

func (c *call) confirmChecksum(p payload) {
	if sum := p.checksum(); sum != nil {
		c.W.Header().Set(p.algorithm.Header(), sum.Value)
	}
}

func putObject(c *call) error {
	condition, err := c.writeCondition()
	if err != nil {
		return err
	}
	body, err := c.upload()
	if err != nil {
		return err
	}
	a := c.attributes()
	object, _, err := c.api.Objects.Put(c.Context(), c.loc, objects.Upload{
		Key: c.key, Body: body, Length: body.length, ContentType: a.contentType, CacheControl: a.cacheControl, Metadata: a.metadata, Condition: condition,
		ClientChecksum: body.checksum, Sender: c.sender(),
	})
	if errors.Is(err, problem.NotFound("object")) && condition.Match == "" {
		return noSuchBucket(err)
	}
	if err != nil {
		return err
	}
	c.confirmChecksum(body)
	c.W.Header().Set("ETag", object.ETag)
	c.W.WriteHeader(http.StatusOK)
	return nil
}

func (c *call) source() (objects.Location, objects.Object, error) {
	raw, version, _ := strings.Cut(c.Header.Get(copySource), "?")
	if version != "" {
		return objects.Location{}, objects.Object{}, fault.NotImplemented("Parcel has no object versions to copy from.")
	}
	decoded, err := url.PathUnescape(raw)
	bucket, key, found := strings.Cut(strings.TrimPrefix(decoded, "/"), "/")
	if err != nil || !found || bucket == "" || key == "" {
		return objects.Location{}, objects.Object{}, fault.Invalid("X-Amz-Copy-Source has to be the bucket and the URL-encoded key.")
	}
	loc, grant, err := c.locate(bucket, authz.Set{authz.ObjectRead})
	if err == nil {
		err = c.checkPrefix(key)
	}
	if err == nil && c.claim.Presigned {
		err = c.checkPresigned(loc, grant, true)
	}
	if err != nil {
		return objects.Location{}, objects.Object{}, err
	}
	object, err := c.api.Objects.Get(c.Context(), loc, key)
	if errors.Is(err, problem.NotFound("object")) {
		err = fault.New(http.StatusNotFound, "NoSuchKey", "The source of the copy does not exist.")
	}
	if err == nil {
		err = c.checkUnprotected(loc, key)
	}
	if match := c.Header.Get(copySourceIfMatch); err == nil && match != "" && match != "*" && strings.Trim(match, `"`) != strings.Trim(object.ETag, `"`) {
		err = fault.New(http.StatusPreconditionFailed, "PreconditionFailed", "The source of the copy has changed.")
	}
	return loc, object, err
}

type copyResult struct {
	XMLName      xml.Name
	LastModified string `xml:"LastModified"`
	ETag         string `xml:"ETag"`
}

func copyObject(c *call) error {
	condition, err := c.writeCondition()
	if err != nil {
		return err
	}
	from, source, err := c.source()
	if err != nil {
		return err
	}
	a := c.attributes()
	replace := false
	switch c.Header.Get("X-Amz-Metadata-Directive") {
	case "", "COPY":
		a = attributes{contentType: source.ContentType, cacheControl: source.CacheControl, metadata: source.Metadata}
	case "REPLACE":
		replace = true
	default:
		return fault.Invalid("X-Amz-Metadata-Directive has to be COPY or REPLACE.")
	}
	result := func(o objects.Object, err error) (any, error) {
		return copyResult{XMLName: xml.Name{Space: namespace, Local: "CopyObjectResult"}, LastModified: stamp(o.UpdatedAt), ETag: o.ETag}, err
	}
	if from.BucketID == c.loc.BucketID && source.Key == c.key {
		if !replace {
			return fault.BadRequest("Copying an object onto itself needs X-Amz-Metadata-Directive: REPLACE.")
		}
		if condition != (objects.Condition{}) {
			return fault.NotImplemented("Changing metadata in place does not support conditions.")
		}
		change := objects.Change{SetCacheControl: true, CacheControl: a.cacheControl, Metadata: a.metadata}
		if a.contentType != "" {
			change.ContentType = &a.contentType
		}
		out, err := result(c.api.Objects.Update(c.Context(), c.loc, c.key, change))
		if err != nil {
			return err
		}
		return c.reply(out)
	}
	body, err := c.api.Objects.Content(c.Context(), source, policy.Members, 0)
	if err != nil {
		return err
	}
	defer body.Close()
	return c.replyWhenDone(func() (any, error) {
		copied, _, err := c.api.Objects.Put(c.Context(), c.loc, objects.Upload{
			Key: c.key, Body: body, Length: source.Size, ContentType: a.contentType, CacheControl: a.cacheControl, Metadata: a.metadata,
			SHA256: source.RawChecksum(), Condition: condition, Sender: c.sender(),
		})
		return result(copied, err)
	})
}

func deleteObject(c *call) error {
	if err := c.api.Objects.Delete(c.Context(), c.loc, c.key); err != nil && !errors.Is(err, problem.NotFound("object")) {
		return err
	}
	c.W.WriteHeader(http.StatusNoContent)
	return nil
}

func deleteObjects(c *call) error {
	var in struct {
		XMLName xml.Name `xml:"Delete"`
		Quiet   bool     `xml:"Quiet"`
		Objects []struct {
			Key        string     `xml:"Key"`
			VersionID  string     `xml:"VersionId"`
			Conditions []xml.Name `xml:",any"`
		} `xml:"Object"`
	}
	if err := c.decode(&in); err != nil {
		return err
	}
	if len(in.Objects) == 0 || len(in.Objects) > maxDeletes {
		return malformedXML()
	}
	type deleted struct {
		Key string `xml:"Key"`
	}
	type failed struct {
		Key     string `xml:"Key"`
		Code    string `xml:"Code"`
		Message string `xml:"Message"`
	}
	return c.replyWhenDone(func() (any, error) {
		out := struct {
			XMLName xml.Name  `xml:"http://s3.amazonaws.com/doc/2006-03-01/ DeleteResult"`
			Deleted []deleted `xml:"Deleted"`
			Errors  []failed  `xml:"Error"`
		}{}
		for _, o := range in.Objects {
			err := error(fault.NotImplemented("Parcel deletes by key only, without versions or conditions."))
			if (o.VersionID == "" || o.VersionID == "null") && len(o.Conditions) == 0 {
				if err = c.checkPrefix(o.Key); err == nil {
					err = c.api.Objects.Delete(c.Context(), c.loc, o.Key)
				}
			}
			if err != nil && !errors.Is(err, problem.NotFound("object")) {
				f := c.explain(err)
				out.Errors = append(out.Errors, failed{Key: o.Key, Code: f.Code, Message: f.Message})
			} else if !in.Quiet {
				out.Deleted = append(out.Deleted, deleted{o.Key})
			}
		}
		return out, nil
	})
}
