package s3api

import (
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/checksum"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/fault"
)

const (
	fullObject = "FULL_OBJECT"
	composite  = "COMPOSITE"

	minPartBytes = 5 << 20
)

func createMultipartUpload(c *call) error {
	name, kind := c.Header.Get("X-Amz-Checksum-Algorithm"), c.Header.Get("X-Amz-Checksum-Type")
	algorithm, known := checksum.Parse(name)
	_, combines := algorithm.FullObject(nil)
	switch {
	case name != "" && !known:
		return fault.BadRequest("Checksum algorithm provided is unsupported.")
	case name == "" && kind != "":
		return fault.BadRequest("X-Amz-Checksum-Type needs X-Amz-Checksum-Algorithm.")
	case kind == "" && algorithm == checksum.CRC64NVME:
		kind = fullObject
	case kind == "" && known:
		kind = composite
	case kind == fullObject && !combines, kind == composite && algorithm == checksum.CRC64NVME, kind != "" && kind != fullObject && kind != composite:
		return fault.BadRequest("This checksum type does not fit the checksum algorithm.")
	}
	a := c.attributes()
	upload, err := c.api.Objects.CreateMultipart(c.Context(), c.loc, objects.NewMultipart{
		Key: c.key, ContentType: a.contentType, CacheControl: a.cacheControl, Metadata: a.metadata,
		ChecksumAlgorithm: string(algorithm), ChecksumType: kind,
	})
	if err != nil {
		return err
	}
	if algorithm != "" {
		c.W.Header().Set("X-Amz-Checksum-Algorithm", string(algorithm))
		c.W.Header().Set("X-Amz-Checksum-Type", kind)
	}
	return c.reply(struct {
		XMLName  xml.Name `xml:"http://s3.amazonaws.com/doc/2006-03-01/ InitiateMultipartUploadResult"`
		Bucket   string   `xml:"Bucket"`
		Key      string   `xml:"Key"`
		UploadID string   `xml:"UploadId"`
	}{Bucket: c.bucket, Key: c.key, UploadID: upload.ID})
}

func (c *call) detail() (objects.MultipartDetail, error) {
	detail, err := c.api.Objects.GetMultipart(c.Context(), c.loc, c.claim.Query().Get("uploadId"))
	if err == nil && detail.Upload.Key != c.key {
		err = problem.NotFound("upload")
	}
	return detail, err
}

func (c *call) partNumber() (int, error) {
	number, err := strconv.Atoi(c.claim.Query().Get("partNumber"))
	if err != nil || number < 1 || number > objects.MaxParts {
		return 0, fault.Invalid("Part number must be an integer between 1 and 10000, inclusive")
	}
	return number, nil
}

func quoted(etag string) string {
	return `"` + strings.Trim(etag, `"`) + `"`
}

func uploadPart(c *call) error {
	number, err := c.partNumber()
	if err != nil {
		return err
	}
	detail, err := c.detail()
	if err != nil {
		return err
	}
	body, err := c.upload()
	if err != nil {
		return err
	}
	part := objects.Part{Number: number, Body: body, Length: body.length, Sender: c.sender()}
	if algorithm := checksum.Algorithm(detail.Upload.ChecksumAlgorithm); algorithm != "" {
		if body.algorithm != "" && body.algorithm != algorithm {
			return fault.BadRequest("Checksum Type mismatch occurred, expected checksum Type: " + string(algorithm) + ", actual checksum Type: " + string(body.algorithm))
		}
		part.Checksum = algorithm.New()
	}
	stored, err := c.api.Objects.PutPart(c.Context(), c.loc, detail.Upload.ID, part)
	if err != nil {
		return err
	}
	c.confirmChecksum(body)
	c.W.Header().Set("ETag", stored.ETag())
	c.W.WriteHeader(http.StatusOK)
	return nil
}

var copyRange = regexp.MustCompile(`^bytes=(\d{1,18})-(\d{1,18})$`)

func uploadPartCopy(c *call) error {
	number, err := c.partNumber()
	if err != nil {
		return err
	}
	detail, err := c.detail()
	if err != nil {
		return err
	}
	_, source, err := c.source()
	if err != nil {
		return err
	}
	from, length := int64(0), source.Size
	if raw := c.Header.Get("X-Amz-Copy-Source-Range"); raw != "" {
		match := copyRange.FindStringSubmatch(raw)
		if match == nil {
			return fault.Invalid("X-Amz-Copy-Source-Range has to be bytes=first-last.")
		}
		first, _ := strconv.ParseInt(match[1], 10, 64)
		last, _ := strconv.ParseInt(match[2], 10, 64)
		if first > last || last >= source.Size {
			return fault.New(http.StatusRequestedRangeNotSatisfiable, "InvalidRange", "The requested range is outside of the source object.")
		}
		from, length = first, last-first+1
	}
	body, err := c.api.Objects.Content(c.Context(), source, policy.Members, from+length)
	if err != nil {
		return err
	}
	defer body.Close()
	if _, err := body.Seek(from, io.SeekStart); err != nil {
		return err
	}
	part := objects.Part{Number: number, Body: io.LimitReader(body, length), Length: length, Sender: c.sender()}
	if algorithm := checksum.Algorithm(detail.Upload.ChecksumAlgorithm); algorithm != "" {
		part.Checksum = algorithm.New()
	}
	return c.replyWhenDone(func() (any, error) {
		stored, err := c.api.Objects.PutPart(c.Context(), c.loc, detail.Upload.ID, part)
		return copyResult{XMLName: xml.Name{Space: namespace, Local: "CopyPartResult"}, LastModified: stamp(stored.UploadedAt), ETag: stored.ETag()}, err
	})
}

const sumElement = "Checksum"

type partSum struct {
	XMLName xml.Name
	Value   string `xml:",chardata"`
}

func (s partSum) MarshalXML(e *xml.Encoder, _ xml.StartElement) error {
	return e.EncodeElement(s.Value, xml.StartElement{Name: s.XMLName})
}

type partSums struct {
	Sums []partSum `xml:",any"`
}

func sumsOf(algorithm, value string) partSums {
	return partSums{Sums: []partSum{{XMLName: xml.Name{Local: sumElement + algorithm}, Value: value}}}
}

type completedPart struct {
	Number int    `xml:"PartNumber"`
	ETag   string `xml:"ETag"`
	partSums
}

func completeMultipartUpload(c *call) error {
	condition, err := c.writeCondition()
	if err != nil {
		return err
	}
	if whole := c.Header.Get("X-Amz-Trailer"); whole != "" {
		return fault.NotImplemented("Send the checksum of the finished object as a header.")
	}
	sums := map[checksum.Algorithm]string{}
	for _, algorithm := range checksum.All {
		if value := c.Header.Get(algorithm.Header()); value != "" {
			sums[algorithm] = value
			c.Header.Del(algorithm.Header())
		}
	}
	c.Header.Del("X-Amz-Sdk-Checksum-Algorithm")
	var in struct {
		XMLName xml.Name        `xml:"CompleteMultipartUpload"`
		Parts   []completedPart `xml:"Part"`
	}
	if err := c.decode(&in); err != nil {
		return err
	}
	if len(in.Parts) == 0 || len(in.Parts) > objects.MaxParts {
		return malformedXML()
	}
	detail, err := c.detail()
	if errors.Is(err, problem.NotFound("upload")) {
		done, err := c.completed(in.Parts)
		if err != nil {
			return err
		}
		return c.reply(c.completeResult(done))
	}
	if err != nil {
		return err
	}
	refs, parts, err := matchParts(detail, in.Parts)
	if err != nil {
		return err
	}
	whole, err := c.checkWhole(detail.Upload, parts, sums)
	if err != nil {
		return err
	}
	return c.replyWhenDone(func() (any, error) {
		object, err := c.api.Objects.CompleteMultipart(c.Context(), c.loc, detail.Upload.ID, refs, condition, whole)
		if errors.Is(err, problem.NotFound("upload")) {
			object, err = c.completed(in.Parts)
		}
		return c.completeResult(object), err
	})
}

func (c *call) completeResult(o objects.Object) any {
	out := struct {
		XMLName  xml.Name `xml:"http://s3.amazonaws.com/doc/2006-03-01/ CompleteMultipartUploadResult"`
		Location string   `xml:"Location"`
		Bucket   string   `xml:"Bucket"`
		Key      string   `xml:"Key"`
		ETag     string   `xml:"ETag"`
		SumType  string   `xml:"ChecksumType,omitempty"`
		partSums
	}{Location: "/" + c.bucket + "/" + objects.EscapeKey(c.key), Bucket: c.bucket, Key: c.key, ETag: o.ETag}
	if sum := o.ClientChecksum; sum != nil {
		out.SumType, out.partSums = sum.Type, sumsOf(sum.Algorithm, sum.Value)
	}
	return out
}

func (c *call) completed(listed []completedPart) (objects.Object, error) {
	parts := make([]objects.PartETag, len(listed))
	for i, p := range listed {
		parts[i] = objects.PartETag{Number: p.Number, ETag: quoted(p.ETag)}
	}
	return c.api.Objects.Completed(c.Context(), c.loc, c.key, c.claim.Query().Get("uploadId"), parts)
}

func matchParts(detail objects.MultipartDetail, listed []completedPart) ([]objects.PartRef, []checksum.Part, error) {
	uploaded := make(map[int]objects.UploadedPart, len(detail.Parts))
	for _, part := range detail.Parts {
		uploaded[part.Number] = part
	}
	refs, parts := make([]objects.PartRef, len(listed)), make([]checksum.Part, len(listed))
	for i, p := range listed {
		stored, found := uploaded[p.Number]
		if i < len(listed)-1 && p.Number >= listed[i+1].Number {
			return nil, nil, fault.New(http.StatusBadRequest, "InvalidPartOrder", "The list of parts was not in ascending order.")
		}
		if !found || quoted(p.ETag) != stored.ETag() {
			return nil, nil, invalidPart(p.Number)
		}
		if i < len(listed)-1 && stored.Size < minPartBytes {
			return nil, nil, fault.New(http.StatusBadRequest, "EntityTooSmall", "Every part except the last needs at least 5 MiB.")
		}
		for _, sum := range p.Sums {
			algorithm, isSum := strings.CutPrefix(sum.XMLName.Local, sumElement)
			if isSum && sum.Value != "" && (algorithm != detail.Upload.ChecksumAlgorithm || sum.Value != base64.StdEncoding.EncodeToString(stored.ClientChecksum)) {
				return nil, nil, invalidPart(p.Number)
			}
		}
		refs[i] = objects.PartRef{Number: p.Number, ChecksumSHA256: stored.ChecksumSHA256}
		parts[i] = checksum.Part{Sum: stored.ClientChecksum, Size: stored.Size}
	}
	return refs, parts, nil
}

func invalidPart(number int) error {
	return fault.New(http.StatusBadRequest, "InvalidPart", fmt.Sprintf("Part %d was not uploaded, or its ETag or checksum does not match.", number))
}

func (c *call) checkWhole(upload objects.MultipartUpload, parts []checksum.Part, sums map[checksum.Algorithm]string) (*objects.ClientChecksum, error) {
	if kind := c.Header.Get("X-Amz-Checksum-Type"); kind != "" && kind != upload.ChecksumType {
		return nil, fault.BadRequest("The checksum type is not the one this upload was created with.")
	}
	if raw := c.Header.Get("X-Amz-Mp-Object-Size"); raw != "" {
		var total int64
		for _, part := range parts {
			total += part.Size
		}
		if raw != strconv.FormatInt(total, 10) {
			return nil, fault.BadRequest("X-Amz-Mp-Object-Size does not match the uploaded parts.")
		}
	}
	whole := wholeChecksum(upload, parts)
	for algorithm, claimed := range sums {
		if whole == nil || string(algorithm) != whole.Algorithm {
			return nil, fault.BadRequest("The checksum algorithm is not the one this upload was created with.")
		}
		if claimed != whole.Value {
			return nil, errBadDigest
		}
	}
	return whole, nil
}

func wholeChecksum(upload objects.MultipartUpload, parts []checksum.Part) *objects.ClientChecksum {
	algorithm := checksum.Algorithm(upload.ChecksumAlgorithm)
	if algorithm == "" {
		return nil
	}
	whole := &objects.ClientChecksum{Algorithm: upload.ChecksumAlgorithm, Type: upload.ChecksumType}
	if whole.Type == fullObject {
		sum, _ := algorithm.FullObject(parts)
		whole.Value = base64.StdEncoding.EncodeToString(sum)
	} else {
		whole.Value = fmt.Sprintf("%s-%d", base64.StdEncoding.EncodeToString(algorithm.Composite(parts)), len(parts))
	}
	return whole
}

func abortMultipartUpload(c *call) error {
	detail, err := c.detail()
	if err != nil {
		return err
	}
	if err := c.api.Objects.AbortMultipart(c.Context(), c.loc, detail.Upload.ID); err != nil {
		return err
	}
	c.W.WriteHeader(http.StatusNoContent)
	return nil
}

func listParts(c *call) error {
	limit, err := c.number("max-parts", maxPage, 1, maxPage)
	if err != nil {
		return err
	}
	after, err := c.number("part-number-marker", 0, 0, objects.MaxParts)
	if err != nil {
		return err
	}
	detail, err := c.detail()
	if err != nil {
		return err
	}
	type part struct {
		Number       int    `xml:"PartNumber"`
		LastModified string `xml:"LastModified"`
		ETag         string `xml:"ETag"`
		Size         int64  `xml:"Size"`
		partSums
	}
	out := struct {
		XMLName              xml.Name `xml:"http://s3.amazonaws.com/doc/2006-03-01/ ListPartsResult"`
		Bucket               string   `xml:"Bucket"`
		Key                  string   `xml:"Key"`
		UploadID             string   `xml:"UploadId"`
		StorageClass         string   `xml:"StorageClass"`
		PartNumberMarker     int      `xml:"PartNumberMarker"`
		NextPartNumberMarker int      `xml:"NextPartNumberMarker"`
		MaxParts             int      `xml:"MaxParts"`
		IsTruncated          bool     `xml:"IsTruncated"`
		ChecksumAlgorithm    string   `xml:"ChecksumAlgorithm,omitempty"`
		ChecksumType         string   `xml:"ChecksumType,omitempty"`
		Parts                []part   `xml:"Part"`
	}{
		Bucket: c.bucket, Key: c.key, UploadID: detail.Upload.ID, StorageClass: "STANDARD", PartNumberMarker: after, MaxParts: limit,
		ChecksumAlgorithm: detail.Upload.ChecksumAlgorithm, ChecksumType: detail.Upload.ChecksumType,
	}
	for _, p := range detail.Parts {
		if p.Number <= after {
			continue
		}
		if len(out.Parts) == limit {
			out.IsTruncated = true
			break
		}
		listed := part{Number: p.Number, LastModified: stamp(p.UploadedAt), ETag: p.ETag(), Size: p.Size}
		if p.ClientChecksum != nil {
			listed.partSums = sumsOf(detail.Upload.ChecksumAlgorithm, base64.StdEncoding.EncodeToString(p.ClientChecksum))
		}
		out.Parts = append(out.Parts, listed)
		out.NextPartNumberMarker = p.Number
	}
	return c.reply(out)
}

func listMultipartUploads(c *call) error {
	limit, err := c.number("max-uploads", maxPage, 1, maxPage)
	if err != nil {
		return err
	}
	encode, err := c.encoder()
	if err != nil {
		return err
	}
	q := c.claim.Query()
	found, err := c.api.Objects.ListMultipartByKey(c.Context(), c.loc, q.Get("prefix"), q.Get("key-marker"), q.Get("upload-id-marker"), limit+1)
	if err != nil {
		return err
	}
	type upload struct {
		Key          string `xml:"Key"`
		UploadID     string `xml:"UploadId"`
		StorageClass string `xml:"StorageClass"`
		Initiated    string `xml:"Initiated"`
	}
	out := struct {
		XMLName            xml.Name `xml:"http://s3.amazonaws.com/doc/2006-03-01/ ListMultipartUploadsResult"`
		Bucket             string   `xml:"Bucket"`
		KeyMarker          string   `xml:"KeyMarker"`
		UploadIDMarker     string   `xml:"UploadIdMarker"`
		NextKeyMarker      string   `xml:"NextKeyMarker,omitempty"`
		NextUploadIDMarker string   `xml:"NextUploadIdMarker,omitempty"`
		Prefix             string   `xml:"Prefix"`
		EncodingType       string   `xml:"EncodingType,omitempty"`
		MaxUploads         int      `xml:"MaxUploads"`
		IsTruncated        bool     `xml:"IsTruncated"`
		Uploads            []upload `xml:"Upload"`
	}{
		Bucket: c.bucket, KeyMarker: encode(q.Get("key-marker")), UploadIDMarker: q.Get("upload-id-marker"),
		Prefix: encode(q.Get("prefix")), EncodingType: q.Get("encoding-type"), MaxUploads: limit, IsTruncated: len(found) > limit,
	}
	for _, m := range found[:min(limit, len(found))] {
		out.Uploads = append(out.Uploads, upload{Key: encode(m.Key), UploadID: m.ID, StorageClass: "STANDARD", Initiated: stamp(m.CreatedAt)})
	}
	if out.IsTruncated {
		last := found[limit-1]
		out.NextKeyMarker, out.NextUploadIDMarker = encode(last.Key), last.ID
	}
	return c.reply(out)
}
