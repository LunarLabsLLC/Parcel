package s3api

import (
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/checksum"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api/fault"
)

type level int

const (
	onService level = iota
	onBucket
	onObject
)

const (
	copySource = "X-Amz-Copy-Source"
	metadata   = "X-Amz-Meta-"
	objectLock = "X-Amz-Bucket-Object-Lock-Enabled"

	copySourceIfMatch = "X-Amz-Copy-Source-If-Match"
)

type operation struct {
	name       string
	method     string
	level      level
	copies     bool
	lists      bool
	selectors  []string
	queries    []string
	headers    []string
	conditions []string
	needs      authz.Set
	handle     func(*call) error
}

var (
	readConditions  = []string{"If-Match", "If-None-Match", "If-Modified-Since", "If-Unmodified-Since", "If-Range", "Range"}
	writeConditions = []string{"If-Match", "If-None-Match"}
	allConditions   = append([]string{"Content-Range"}, readConditions...)

	commonHeaders = []string{"X-Amz-Date", "X-Amz-Content-Sha256", "X-Amz-User-Agent"}
	bodyHeaders   = append(checksumHeaders(), "X-Amz-Decoded-Content-Length", "X-Amz-Trailer", "X-Amz-Sdk-Checksum-Algorithm")
	createHeaders = []string{metadata, "X-Amz-Acl", "X-Amz-Storage-Class"}

	unstoredHeaders = []string{"Content-Disposition", "Content-Language", "Expires", "X-Amz-Website-Redirect-Location"}
)

func checksumHeaders() []string {
	names := make([]string, len(checksum.All))
	for i, algorithm := range checksum.All {
		names[i] = algorithm.Header()
	}
	return names
}

func operations() []operation {
	listObject, readObject, writeObject := authz.Set{authz.ObjectList}, authz.Set{authz.ObjectRead}, authz.Set{authz.ObjectWrite}
	anyAccess := authz.Set{authz.BucketRead, authz.ObjectList, authz.ObjectRead, authz.ObjectWrite, authz.ObjectDelete}
	return []operation{
		{name: "ListBuckets", method: http.MethodGet, level: onService, lists: true, needs: authz.Set{authz.BucketRead}, handle: listBuckets},

		{name: "HeadBucket", method: http.MethodHead, level: onBucket, needs: anyAccess, handle: headBucket},
		{name: "CreateBucket", method: http.MethodPut, level: onBucket, needs: anyAccess,
			headers: append([]string{objectLock}, bodyHeaders...), handle: createBucket},
		{name: "GetBucketLocation", method: http.MethodGet, level: onBucket, selectors: []string{"location"}, needs: anyAccess, handle: getBucketLocation},
		{name: "GetBucketVersioning", method: http.MethodGet, level: onBucket, selectors: []string{"versioning"}, needs: anyAccess, handle: getBucketVersioning},
		{name: "ListObjects", method: http.MethodGet, level: onBucket, needs: listObject, handle: listObjects,
			queries: []string{"prefix", "delimiter", "marker", "max-keys", "encoding-type"}},
		{name: "ListObjectsV2", method: http.MethodGet, level: onBucket, selectors: []string{"list-type"}, needs: listObject, handle: listObjectsV2,
			queries: []string{"prefix", "delimiter", "start-after", "continuation-token", "max-keys", "encoding-type", "fetch-owner"}},
		{name: "ListMultipartUploads", method: http.MethodGet, level: onBucket, lists: true, selectors: []string{"uploads"}, needs: writeObject, handle: listMultipartUploads,
			queries: []string{"prefix", "key-marker", "upload-id-marker", "max-uploads", "encoding-type"}},
		{name: "DeleteObjects", method: http.MethodPost, level: onBucket, selectors: []string{"delete"}, needs: authz.Set{authz.ObjectDelete},
			headers: bodyHeaders, handle: deleteObjects},

		{name: "GetObject", method: http.MethodGet, level: onObject, needs: readObject, headers: []string{"X-Amz-Checksum-Mode"}, conditions: readConditions, handle: getObject},
		{name: "HeadObject", method: http.MethodHead, level: onObject, needs: readObject, headers: []string{"X-Amz-Checksum-Mode"}, conditions: readConditions, handle: getObject},
		{name: "GetObjectTagging", method: http.MethodGet, level: onObject, selectors: []string{"tagging"}, needs: readObject, handle: getObjectTagging},
		{name: "PutObject", method: http.MethodPut, level: onObject, needs: writeObject, headers: slices.Concat(bodyHeaders, createHeaders),
			conditions: writeConditions, handle: putObject},
		{name: "CopyObject", method: http.MethodPut, level: onObject, copies: true, needs: writeObject,
			headers: append([]string{copySource, copySourceIfMatch, "X-Amz-Metadata-Directive"}, createHeaders...), conditions: writeConditions, handle: copyObject},
		{name: "DeleteObject", method: http.MethodDelete, level: onObject, needs: authz.Set{authz.ObjectDelete}, handle: deleteObject},

		{name: "CreateMultipartUpload", method: http.MethodPost, level: onObject, selectors: []string{"uploads"}, needs: writeObject,
			headers: append([]string{"X-Amz-Checksum-Algorithm", "X-Amz-Checksum-Type"}, createHeaders...), handle: createMultipartUpload},
		{name: "UploadPart", method: http.MethodPut, level: onObject, selectors: []string{"uploadId", "partNumber"}, needs: writeObject,
			headers: bodyHeaders, handle: uploadPart},
		{name: "UploadPartCopy", method: http.MethodPut, level: onObject, copies: true, selectors: []string{"uploadId", "partNumber"}, needs: writeObject,
			headers: []string{copySource, copySourceIfMatch, "X-Amz-Copy-Source-Range"}, handle: uploadPartCopy},
		{name: "ListParts", method: http.MethodGet, level: onObject, selectors: []string{"uploadId"}, needs: writeObject,
			queries: []string{"max-parts", "part-number-marker"}, handle: listParts},
		{name: "CompleteMultipartUpload", method: http.MethodPost, level: onObject, selectors: []string{"uploadId"}, needs: writeObject,
			headers: append([]string{"X-Amz-Checksum-Type", "X-Amz-Mp-Object-Size"}, bodyHeaders...), conditions: writeConditions, handle: completeMultipartUpload},
		{name: "AbortMultipartUpload", method: http.MethodDelete, level: onObject, selectors: []string{"uploadId"}, needs: writeObject, handle: abortMultipartUpload},
	}
}

var supported = operations()

func (op *operation) reads() bool {
	return op.needs.Has(authz.ObjectRead) || op.needs.Has(authz.ObjectList)
}

func selectOperation(c *call) (*operation, bool) {
	at := onObject
	switch {
	case c.bucket == "":
		at = onService
	case c.key == "":
		at = onBucket
	}
	query := c.URL.Query()
	copies := len(c.Header.Values(copySource)) > 0 || query.Has(copySource) || query.Has(strings.ToLower(copySource))
	var best *operation
	for i := range supported {
		op := &supported[i]
		if op.method != c.Method || op.level != at || op.copies != copies || !all(op.selectors, query.Has) {
			continue
		}
		if best == nil || len(op.selectors) > len(best.selectors) {
			best = op
		}
	}
	if best == nil {
		return &operation{name: "NotImplemented", level: at}, false
	}
	return best, true
}

func all(names []string, holds func(string) bool) bool {
	return !slices.ContainsFunc(names, func(name string) bool { return !holds(name) })
}

func (c *call) checkSupported() error {
	for name, values := range c.claim.Query() {
		if name != "x-id" && !slices.Contains(c.op.selectors, name) && !slices.Contains(c.op.queries, name) {
			return fault.NotImplemented("This server does not support the parameter " + strconv.Quote(name) + " for " + c.op.name + ".")
		}
		if len(values) != 1 {
			return fault.Invalid("The parameter " + strconv.Quote(name) + " may appear only once.")
		}
	}
	for name, values := range c.Header {
		refused := slices.Contains(allConditions, name) && !slices.Contains(c.op.conditions, name) ||
			slices.Contains(unstoredHeaders, name) && c.Method != http.MethodGet && c.Method != http.MethodHead ||
			strings.HasPrefix(name, "X-Amz-") && !c.op.accepts(name)
		if refused {
			return fault.NotImplemented("This server does not support the header " + name + " for " + c.op.name + ".")
		}
		if len(values) != 1 && strings.HasPrefix(name, "X-Amz-") {
			return fault.Invalid("The header " + name + " may appear only once.")
		}
	}
	return c.checkStorageOptions()
}

func (op *operation) accepts(header string) bool {
	return slices.Contains(commonHeaders, header) || slices.ContainsFunc(op.headers, func(allowed string) bool {
		return allowed == header || allowed == metadata && strings.HasPrefix(header, metadata)
	})
}

func (c *call) checkStorageOptions() error {
	switch c.Header.Get("X-Amz-Acl") {
	case "", "private", "bucket-owner-full-control":
	default:
		return fault.New(http.StatusBadRequest, "AccessControlListNotSupported", "Parcel has no object ACLs. The bucket visibility decides who can read.")
	}
	if class := c.Header.Get("X-Amz-Storage-Class"); class != "" && class != "STANDARD" {
		return fault.New(http.StatusBadRequest, "InvalidStorageClass", "Parcel has one storage class, STANDARD.")
	}
	if lock := c.Header.Get(objectLock); lock != "" && !strings.EqualFold(lock, "false") {
		return fault.NotImplemented("Parcel has no object lock.")
	}
	for encoding := range strings.SplitSeq(c.Header.Get("Content-Encoding"), ",") {
		if encoding = strings.TrimSpace(encoding); encoding != "" && encoding != "aws-chunked" && encoding != "identity" {
			return fault.NotImplemented("Parcel does not store a Content-Encoding. Upload the file without one.")
		}
	}
	return nil
}

func Operations() []string {
	names := make([]string, len(supported))
	for i, op := range supported {
		names[i] = op.name
	}
	return names
}
