package s3api

import (
	"encoding/xml"
	"net/http"

	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/fault"
)

type owner struct {
	ID string `xml:"ID"`
}

func listBuckets(c *call) error {
	found, err := c.api.Buckets.Reachable(c.Context(), c.Grant)
	if err != nil {
		return err
	}
	type bucket struct {
		Name         string `xml:"Name"`
		CreationDate string `xml:"CreationDate"`
	}
	out := struct {
		XMLName xml.Name `xml:"http://s3.amazonaws.com/doc/2006-03-01/ ListAllMyBucketsResult"`
		Owner   owner    `xml:"Owner"`
		Buckets []bucket `xml:"Buckets>Bucket"`
	}{Owner: owner{ID: c.Grant.OrgID}}
	for _, b := range found {
		out.Buckets = append(out.Buckets, bucket{Name: b.Name, CreationDate: stamp(b.CreatedAt)})
	}
	return c.reply(out)
}

func headBucket(c *call) error {
	c.W.Header().Set("X-Amz-Bucket-Region", Region)
	c.W.WriteHeader(http.StatusOK)
	return nil
}

func createBucket(*call) error {
	return fault.New(http.StatusConflict, "BucketAlreadyOwnedByYou", "This bucket already exists. Create further buckets in Parcel.")
}

func getBucketLocation(c *call) error {
	return c.reply(struct {
		XMLName xml.Name `xml:"http://s3.amazonaws.com/doc/2006-03-01/ LocationConstraint"`
	}{})
}

func getBucketVersioning(c *call) error {
	return c.reply(struct {
		XMLName xml.Name `xml:"http://s3.amazonaws.com/doc/2006-03-01/ VersioningConfiguration"`
	}{})
}
