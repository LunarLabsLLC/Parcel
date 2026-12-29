package httpapi

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/apikeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/shares"
	"github.com/LunarLabsLLC/Parcel/backend/internal/shares/settings"
)

const (
	snippetName       = "snippet.txt"
	formOverhead      = 1 << 20
	shareXVersion     = "17.0.0"
	shareXDestination = "ImageUploader, TextUploader, FileUploader"
)

func (s *Server) listShares(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	q := rq.URL.Query()
	filter := shares.Filter{
		Search: q.Get("search"), Status: shares.Status(q.Get("status")), CreatedBy: q.Get("created_by"), BucketID: q.Get("bucket_id"), Key: q.Get("key"),
	}
	for _, reach := range q["reach"] {
		filter.Reaches = append(filter.Reaches, shares.Reach(reach))
	}
	if raw := q.Get("password_protected"); raw != "" {
		protected, err := strconv.ParseBool(raw)
		if err != nil {
			return problem.InvalidField("password_protected", "must be true or false")
		}
		filter.PasswordProtected = &protected
	}
	list, err := s.Shares.List(rq.Context(), rq.Grant, filter, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) createShare(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		BucketID     string                           `json:"bucket_id"`
		Key          string                           `json:"key"`
		Visibility   *settings.Visibility             `json:"visibility"`
		Password     *string                          `json:"password"`
		ExpiresAt    transport.Optional[time.Time]    `json:"expires_at"`
		MaxDownloads *int64                           `json:"max_downloads"`
		ShowSender   bool                             `json:"show_sender"`
		Embed        transport.Optional[shares.Embed] `json:"embed"`
	}](rq)
	if err != nil {
		return err
	}
	if err := rq.Grant.Require(authz.ObjectRead); err != nil {
		return err
	}
	rules, err := s.shareRules(rq)
	if err != nil {
		return err
	}
	plan, err := apply(rules, settings.Choice{Visibility: in.Visibility}, in.Password != nil)
	if err != nil {
		return err
	}
	if plan.Visibility == settings.Members {
		return settings.LinksOff()
	}
	link := shares.Settings{Password: in.Password, ExpiresAt: in.ExpiresAt.Value, MaxDownloads: in.MaxDownloads, ShowSender: in.ShowSender, Embed: in.Embed.Value}
	if !in.ExpiresAt.Set {
		link.ExpiresAt = plan.DefaultExpiry.From(time.Now())
	}
	if !in.Embed.Set {
		link.Embed = &shares.Embed{}
	}
	if in.BucketID == "" && rules.DefaultBucketID == nil {
		return problem.InvalidField("bucket_id", "is required, because no default bucket is set")
	} else if in.BucketID == "" {
		in.BucketID = *rules.DefaultBucketID
	}
	loc, err := s.Objects.Locate(rq.Context(), in.BucketID)
	if err != nil {
		return err
	}
	if loc.OrgID != rq.Grant.OrgID || loc.ProjectID != rq.Grant.ProjectID {
		return problem.NotFound("bucket")
	}
	object, err := s.Objects.Get(rq.Context(), loc, in.Key)
	if err != nil {
		return err
	}
	share, err := s.share(rq, loc, object, link)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, share)
}

func (s *Server) shareRules(rq *transport.Request) (settings.Effective, error) {
	rules, err := s.ShareSettings.For(rq.Context(), rq.Grant.OrgID, rq.Grant.ProjectID)
	if key := rq.Principal.APIKey; key != nil {
		rules = rules.ForKey((*settings.Lifetime)(key.ShareLifetime))
	}
	return rules, err
}

func apply(rules settings.Effective, choice settings.Choice, protected bool) (settings.Effective, error) {
	var fields validate.Fields
	choice.Check(&fields)
	if err := fields.Err(); err != nil {
		return settings.Effective{}, err
	}
	return rules.Apply(choice, protected)
}

func (s *Server) share(rq *transport.Request, loc objects.Location, object objects.Object, link shares.Settings) (shares.Share, error) {
	if err := s.Objects.PrepareLink(rq.Context(), loc, object.Key); err != nil {
		return shares.Share{}, err
	}
	return s.Shares.Create(rq.Context(), object, loc, rq.Grant, link)
}

func (s *Server) getShare(rq *transport.Request) error {
	id, err := pathID(rq, "share_id", "share link")
	if err != nil {
		return err
	}
	share, err := s.Shares.Get(rq.Context(), rq.Grant, id)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, share)
}

func (s *Server) updateShare(rq *transport.Request) error {
	if err := rq.Grant.Require(authz.ObjectRead); err != nil {
		return err
	}
	id, err := pathID(rq, "share_id", "share link")
	if err != nil {
		return err
	}
	in, err := transport.Decode[struct {
		Password     transport.Optional[string]       `json:"password"`
		ExpiresAt    transport.Optional[time.Time]    `json:"expires_at"`
		MaxDownloads transport.Optional[int64]        `json:"max_downloads"`
		ShowSender   *bool                            `json:"show_sender"`
		Embed        transport.Optional[shares.Embed] `json:"embed"`
	}](rq)
	if err != nil {
		return err
	}
	share, err := s.Shares.Update(rq.Context(), rq.Grant, id, shares.Change{
		SetPassword: in.Password.Set, SetExpiry: in.ExpiresAt.Set, SetMaxDownloads: in.MaxDownloads.Set, SetEmbed: in.Embed.Set, ShowSender: in.ShowSender,
		Settings: shares.Settings{Password: in.Password.Value, ExpiresAt: in.ExpiresAt.Value, MaxDownloads: in.MaxDownloads.Value, Embed: in.Embed.Value},
	})
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, share)
}

func (s *Server) revokeShare(rq *transport.Request) error {
	id, err := pathID(rq, "share_id", "share link")
	if err != nil {
		return err
	}
	if err := s.Shares.Revoke(rq.Context(), rq.Grant, id); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) restoreShare(rq *transport.Request) error {
	if err := rq.Grant.Require(authz.ObjectRead); err != nil {
		return err
	}
	id, err := pathID(rq, "share_id", "share link")
	if err != nil {
		return err
	}
	share, err := s.Shares.Restore(rq.Context(), rq.Grant, id)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, share)
}

type uploadOptions struct {
	settings.Choice
	MaxDownloads *int64 `json:"max_downloads"`
}

func readUploadOptions(q url.Values) (uploadOptions, error) {
	var fields validate.Fields
	text := func(name string) *string {
		if !q.Has(name) {
			return nil
		}
		value := q.Get(name)
		return &value
	}
	number := func(name string) *int64 {
		raw := text(name)
		if raw == nil {
			return nil
		}
		value, err := strconv.ParseInt(*raw, 10, 64)
		if err != nil {
			fields.Add(name, "must be a whole number")
		}
		return &value
	}
	o := uploadOptions{MaxDownloads: number("max_downloads"), Choice: settings.Choice{
		Expiry: (*settings.Lifetime)(number("expires_in_seconds")), Visibility: (*settings.Visibility)(text("visibility")),
		Naming: (*settings.Naming)(text("naming")), Folder: text("folder"), DatePattern: (*settings.DatePattern)(text("date_pattern")),
	}}
	return o, fields.Err()
}

func (o uploadOptions) plan(rules settings.Effective, loc objects.Location, protected bool) (settings.Effective, error) {
	if o.MaxDownloads != nil && *o.MaxDownloads < 1 {
		return settings.Effective{}, problem.InvalidField("max_downloads", "must be at least 1")
	}
	plan, err := apply(rules, o.Choice, protected)
	if err == nil && plan.Visibility == settings.Members && (protected || o.Expiry != nil || o.MaxDownloads != nil) {
		err = problem.InvalidField("visibility", "files for members have no link that could expire, run out or have a password")
	}
	if err == nil && plan.Visibility == settings.Members && loc.Public {
		err = problem.Conflict("bucket_is_public", "Everyone can open the files of a public bucket. Use a private bucket for files that only members may see.")
	}
	return plan, err
}

func (o uploadOptions) parameters() map[string]string {
	q := map[string]string{}
	for name, value := range map[string]*string{
		"visibility": (*string)(o.Visibility), "naming": (*string)(o.Naming), "folder": o.Folder, "date_pattern": (*string)(o.DatePattern),
	} {
		if value != nil {
			q[name] = *value
		}
	}
	if o.MaxDownloads != nil {
		q["max_downloads"] = strconv.FormatInt(*o.MaxDownloads, 10)
	}
	return q
}

type sharedUpload struct {
	URL    string         `json:"url"`
	Share  *shares.Share  `json:"share"`
	Object objects.Object `json:"object"`
}

func (s *Server) uploadShare(rq *transport.Request) error {
	if err := rq.Grant.RequireOfRole(authz.ObjectWrite); err != nil {
		return err
	}
	options, err := readUploadOptions(rq.URL.Query())
	if err != nil {
		return err
	}
	link := shares.Settings{MaxDownloads: options.MaxDownloads, Embed: &shares.Embed{}}
	if given := rq.Header.Get("X-Share-Password"); given != "" {
		link.Password = &given
	}
	loc, err := s.locate(rq)
	if err != nil {
		return err
	}
	currentPlan := func() (settings.Effective, error) {
		rules, err := s.shareRules(rq)
		if err != nil {
			return settings.Effective{}, err
		}
		return options.plan(rules, loc, link.Password != nil)
	}
	if _, err := currentPlan(); err != nil {
		return err
	}
	if err := s.Shares.Check(&link); err != nil {
		return err
	}
	upload, err := s.sentFile(rq)
	if err != nil {
		return err
	}
	plan, err := currentPlan()
	if err != nil {
		return err
	}
	name := upload.Key
	if plan.Naming == settings.Random {
		name = strings.ToLower(rand.Text()[:12] + safeExtension.FindString(name))
	}
	upload.Key = path.Join(plan.Folder, plan.DatePattern.Folder(time.Now()), name)
	linked := plan.Visibility != settings.Members
	if linked {
		if err := s.Policy.LinksOpen(rq.Context()); err != nil {
			return err
		}
	}
	object, _, err := s.Objects.Put(rq.Context(), loc, upload)
	if err != nil {
		return err
	}
	out := sharedUpload{Object: object}
	if linked {
		link.ExpiresAt = plan.DefaultExpiry.From(time.Now())
		share, err := s.share(rq, loc, object, link)
		if err != nil {
			s.Objects.Withdraw(rq.Context(), loc, object)
			return err
		}
		out.URL, out.Share = share.URL, &share
	} else if out.URL, err = s.memberURL(rq, loc, object.Key); err != nil {
		return err
	}
	if strings.HasPrefix(rq.Header.Get("Accept"), "text/plain") {
		rq.W.Header().Set("Content-Type", "text/plain; charset=utf-8")
		rq.W.Header().Set("Cache-Control", "no-store")
		rq.W.WriteHeader(http.StatusCreated)
		_, err := fmt.Fprintln(rq.W, out.URL)
		return err
	}
	return rq.JSON(http.StatusCreated, out)
}

func (s *Server) memberURL(rq *transport.Request, loc objects.Location, key string) (string, error) {
	project, err := s.Tenancy.GetProject(rq.Context(), rq.Grant)
	if err != nil {
		return "", err
	}
	return s.cfg.PublicURL.String() + "/" + loc.OrgID + "/" + project.Slug + "/storage/" + loc.BucketName + "?" + url.Values{"object": {key}}.Encode(), nil
}

func (s *Server) sentFile(rq *transport.Request) (objects.Upload, error) {
	sha, err := expectedChecksum(rq)
	if err != nil {
		return objects.Upload{}, err
	}
	upload := objects.Upload{Body: rq.Stream(), Length: rq.ContentLength, ContentType: rq.Header.Get("Content-Type"), Condition: objects.Condition{CreateOnly: true}, SHA256: sha,
		Sender: objects.Sender{StillAllowed: rq.StillAllowed}}
	name := rq.URL.Query().Get("filename")
	mediaType, _, _ := mime.ParseMediaType(upload.ContentType)
	if mediaType == "multipart/form-data" {
		part, err := formFile(rq, s.cfg.MaxUploadBytes+formOverhead)
		if err != nil {
			return objects.Upload{}, err
		}
		upload.Body, upload.Length, upload.ContentType = transport.Sent{Reader: part}, -1, part.Header.Get("Content-Type")
		mediaType = ""
		if name == "" && part.FileName() != "" {
			name = path.Base(strings.ReplaceAll(part.FileName(), `\`, "/"))
		}
	}
	if name == "" {
		if mediaType != "" && mediaType != "application/x-www-form-urlencoded" && mediaType != "text/plain" {
			return objects.Upload{}, problem.InvalidField("filename", "is required for anything but text")
		}
		name = snippetName
	}
	if reason := objects.CheckKey(name); reason != "" || strings.Contains(name, "/") {
		return objects.Upload{}, problem.InvalidField("filename", "must be a plain file name without invisible characters")
	}
	upload.Key = name
	return upload, nil
}

var safeExtension = regexp.MustCompile(`\.[A-Za-z0-9]{1,10}$`)

func formFile(rq *transport.Request, most int64) (*multipart.Part, error) {
	rq.Body = http.MaxBytesReader(rq.W, struct {
		io.Reader
		io.Closer
	}{rq.Stream(), rq.Body}, most)
	form, err := rq.MultipartReader()
	for err == nil {
		var part *multipart.Part
		if part, err = form.NextPart(); err == nil && part.FormName() == "file" {
			return part, nil
		}
	}
	if errors.Is(err, io.EOF) {
		return nil, problem.InvalidField("file", "is required")
	}
	if refusal, known := errors.AsType[*problem.Error](err); known {
		return nil, refusal
	}
	return nil, problem.New(http.StatusBadRequest, "malformed_form", "The form cannot be read.")
}

type shareXConfig struct {
	Version         string            `json:"Version"`
	Name            string            `json:"Name"`
	DestinationType string            `json:"DestinationType"`
	RequestMethod   string            `json:"RequestMethod"`
	RequestURL      string            `json:"RequestURL"`
	Parameters      map[string]string `json:"Parameters"`
	Headers         map[string]string `json:"Headers"`
	Body            string            `json:"Body"`
	FileFormName    string            `json:"FileFormName"`
	URL             string            `json:"URL"`
	ErrorMessage    string            `json:"ErrorMessage"`
}

func (s *Server) createShareXConfig(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name      string                        `json:"name"`
		ExpiresAt transport.Optional[time.Time] `json:"expires_at"`
		Upload    uploadOptions                 `json:"upload"`
	}](rq)
	if err != nil {
		return err
	}
	if !in.ExpiresAt.Set {
		return problem.InvalidField("expires_at", "is required; send null for a key that never expires")
	}
	rules, err := s.shareRules(rq)
	if err != nil {
		return err
	}
	asked := rules.Visibility
	if in.Upload.Visibility != nil {
		asked = *in.Upload.Visibility
	}
	loc, err := s.locate(rq)
	if err != nil {
		return err
	}
	if err := loc.CheckWritable(); err != nil {
		return err
	}
	if _, err := in.Upload.plan(rules, loc, asked == settings.Password); err != nil {
		return err
	}
	_, token, err := s.APIKeys.Create(rq.Context(), rq.Grant,
		apikeys.NewKey{Name: in.Name, Scopes: authz.Set{authz.SharesCreate}, BucketID: &loc.BucketID, ExpiresAt: in.ExpiresAt.Value, ShareLifetime: in.Upload.Expiry})
	if err != nil {
		return err
	}
	rq.W.Header().Set("Content-Disposition", transport.ContentDisposition(attachment, "parcel-"+loc.BucketName+".sxcu"))
	return rq.JSON(http.StatusCreated, shareXConfig{
		Version: shareXVersion, Name: "Parcel " + loc.BucketName, DestinationType: shareXDestination, RequestMethod: http.MethodPost,
		RequestURL: s.cfg.PublicURL.String() + apiPrefix + "/orgs/" + loc.OrgID + "/projects/" + loc.ProjectID + "/buckets/" + loc.BucketID + "/shares",
		Parameters: in.Upload.parameters(), Headers: map[string]string{"Authorization": "Bearer " + token},
		Body: "MultipartFormData", FileFormName: "file", URL: "{json:url}", ErrorMessage: "{json:detail}",
	})
}
