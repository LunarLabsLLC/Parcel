package s3api

import (
	"encoding/xml"
	"strconv"

	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/fault"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/sigv4"
)

const maxPage = 1000

type listedObject struct {
	Key          string `xml:"Key"`
	LastModified string `xml:"LastModified"`
	ETag         string `xml:"ETag"`
	Size         int64  `xml:"Size"`
	StorageClass string `xml:"StorageClass"`
	Owner        *owner `xml:"Owner,omitempty"`
}

type commonPrefix struct {
	Prefix string `xml:"Prefix"`
}

type listing struct {
	XMLName               xml.Name       `xml:"http://s3.amazonaws.com/doc/2006-03-01/ ListBucketResult"`
	Name                  string         `xml:"Name"`
	Prefix                string         `xml:"Prefix"`
	Delimiter             string         `xml:"Delimiter,omitempty"`
	Marker                *string        `xml:"Marker"`
	NextMarker            string         `xml:"NextMarker,omitempty"`
	StartAfter            string         `xml:"StartAfter,omitempty"`
	ContinuationToken     string         `xml:"ContinuationToken,omitempty"`
	NextContinuationToken string         `xml:"NextContinuationToken,omitempty"`
	KeyCount              *int           `xml:"KeyCount"`
	MaxKeys               int            `xml:"MaxKeys"`
	EncodingType          string         `xml:"EncodingType,omitempty"`
	IsTruncated           bool           `xml:"IsTruncated"`
	Contents              []listedObject `xml:"Contents"`
	CommonPrefixes        []commonPrefix `xml:"CommonPrefixes"`
}

func (c *call) number(name string, fallback, low, high int) (int, error) {
	raw := c.claim.Query().Get(name)
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < low || n > 1<<31-1 {
		return 0, fault.Invalid("The value of " + name + " is not valid.")
	}
	return min(n, high), nil
}

func (c *call) encoder() (func(string) string, error) {
	switch c.claim.Query().Get("encoding-type") {
	case "":
		return func(value string) string { return value }, nil
	case "url":
		return func(value string) string { return sigv4.Escape(value, true) }, nil
	}
	return nil, fault.Invalid("Invalid Encoding Method specified in Request")
}

func (c *call) list(after, cursor string, withOwner bool) (listing, objects.Listing, error) {
	q := c.claim.Query()
	limit, err := c.number("max-keys", maxPage, 0, maxPage)
	if err != nil {
		return listing{}, objects.Listing{}, err
	}
	encode, err := c.encoder()
	if err != nil {
		return listing{}, objects.Listing{}, err
	}
	var found objects.Listing
	if limit > 0 {
		found, err = c.api.Objects.List(c.Context(), c.loc, objects.ListOptions{
			Prefix: q.Get("prefix"), Delimiter: q.Get("delimiter"), After: after, Page: paging.Page{Limit: limit, Cursor: cursor},
		})
		if err != nil {
			return listing{}, objects.Listing{}, err
		}
	}
	out := listing{
		Name: c.bucket, Prefix: encode(q.Get("prefix")), Delimiter: encode(q.Get("delimiter")), MaxKeys: limit,
		EncodingType: q.Get("encoding-type"), IsTruncated: found.NextCursor != nil,
	}
	var listedBy *owner
	if withOwner {
		listedBy = &owner{ID: c.loc.OrgID}
	}
	for _, o := range found.Data {
		out.Contents = append(out.Contents, listedObject{
			Key: encode(o.Key), LastModified: stamp(o.UpdatedAt), ETag: o.ETag, Size: o.Size, StorageClass: "STANDARD", Owner: listedBy,
		})
	}
	for _, prefix := range found.Prefixes {
		out.CommonPrefixes = append(out.CommonPrefixes, commonPrefix{encode(prefix)})
	}
	return out, found, nil
}

func listObjects(c *call) error {
	encode, err := c.encoder()
	if err != nil {
		return err
	}
	marker := c.claim.Query().Get("marker")
	out, found, err := c.list(marker, "", true)
	if err != nil {
		return err
	}
	marker = encode(marker)
	out.Marker = &marker
	if out.IsTruncated {
		var last string
		if n := len(found.Data); n > 0 {
			last = found.Data[n-1].Key
		}
		if n := len(found.Prefixes); n > 0 {
			last = max(last, found.Prefixes[n-1])
		}
		out.NextMarker = encode(last)
	}
	return c.reply(out)
}

func listObjectsV2(c *call) error {
	encode, err := c.encoder()
	if err != nil {
		return err
	}
	q := c.claim.Query()
	if q.Get("list-type") != "2" {
		return fault.Invalid("list-type has to be 2.")
	}
	token := q.Get("continuation-token")
	if q.Has("continuation-token") && token == "" {
		return fault.Invalid("The continuation token provided is incorrect")
	}
	out, found, err := c.list(q.Get("start-after"), token, q.Get("fetch-owner") == "true")
	if err != nil {
		return err
	}
	count := len(found.Data) + len(found.Prefixes)
	out.KeyCount, out.StartAfter, out.ContinuationToken = &count, encode(q.Get("start-after")), token
	if found.NextCursor != nil {
		out.NextContinuationToken = *found.NextCursor
	}
	return c.reply(out)
}
