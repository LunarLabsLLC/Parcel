package settings

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

type Lifetime int64

const (
	Forever Lifetime = 0

	shortest Lifetime = 60
	longest  Lifetime = 10 * 365 * day
	day      Lifetime = 24 * hour
	hour     Lifetime = 60 * 60

	standard  = 30 * day
	clockSkew = 5 * time.Minute

	longestFolder = 512
)

func (l Lifetime) valid() bool {
	return l == Forever || l >= shortest && l <= longest
}

func (l Lifetime) exceeds(limit Lifetime) bool {
	return limit != Forever && (l == Forever || l > limit)
}

func (l Lifetime) From(start time.Time) *time.Time {
	if l == Forever {
		return nil
	}
	end := start.Add(time.Duration(l) * time.Second)
	return &end
}

func (l Lifetime) String() string {
	switch {
	case l >= 2*day && l%day == 0:
		return fmt.Sprintf("%d days", int64(l/day))
	case l >= 2*hour && l%hour == 0:
		return fmt.Sprintf("%d hours", int64(l/hour))
	}
	return fmt.Sprintf("%d seconds", int64(l))
}

type Visibility string

const (
	Public   Visibility = "public"
	Password Visibility = "password"
	Members  Visibility = "members"
)

var byOpenness = []Visibility{Members, Password, Public}

func (v Visibility) opener(than Visibility) bool {
	return slices.Index(byOpenness, v) > slices.Index(byOpenness, than)
}

type Naming string

const (
	Random   Naming = "random"
	Original Naming = "original"
)

type DatePattern string

const noDate DatePattern = "none"

var layouts = map[DatePattern]string{
	noDate: "", "YYYY-MM": "2006-01", "YYYY-MM-DD": "2006-01-02", "YYYY/MM": "2006/01", "YYYY/MM/DD": "2006/01/02",
}

func (d DatePattern) Folder(at time.Time) string {
	return at.UTC().Format(layouts[d])
}

type Choice struct {
	Expiry      *Lifetime    `json:"expires_in_seconds"`
	Visibility  *Visibility  `json:"visibility"`
	Naming      *Naming      `json:"naming"`
	Folder      *string      `json:"folder"`
	DatePattern *DatePattern `json:"date_pattern"`
}

func (c Choice) Check(fields *validate.Fields) {
	checkLifetime(fields, "expires_in_seconds", c.Expiry)
	if c.Visibility != nil && !slices.Contains(byOpenness, *c.Visibility) {
		fields.Add("visibility", "must be public, password or members")
	}
	if c.Naming != nil && *c.Naming != Random && *c.Naming != Original {
		fields.Add("naming", "must be random or original")
	}
	if c.Folder != nil && *c.Folder != "" && (len(*c.Folder) > longestFolder || strings.HasSuffix(*c.Folder, "/") || objects.CheckKey(*c.Folder) != "") {
		fields.Add("folder", "A folder is a path such as screenshots/desk, with no slash at either end.")
	}
	if c.DatePattern != nil {
		if _, known := layouts[*c.DatePattern]; !known {
			fields.Add("date_pattern", "must be none, YYYY-MM, YYYY-MM-DD, YYYY/MM or YYYY/MM/DD")
		}
	}
}

func checkLifetime(fields *validate.Fields, name string, l *Lifetime) {
	if l != nil && !l.valid() {
		fields.Add(name, "must be 0 for a permanent link, or from 60 to 315360000")
	}
}

type Settings struct {
	DefaultBucketID     *string      `json:"default_bucket_id"`
	DefaultExpiry       *Lifetime    `json:"default_expires_in_seconds"`
	MaxExpiry           *Lifetime    `json:"max_expires_in_seconds"`
	Visibility          *Visibility  `json:"visibility"`
	RequirePassword     *bool        `json:"require_password"`
	Naming              *Naming      `json:"naming"`
	Folder              *string      `json:"folder"`
	DatePattern         *DatePattern `json:"date_pattern"`
	ProjectsMayOverride *bool        `json:"projects_may_override"`
	MembersMayOverride  *bool        `json:"members_may_override"`
	RevocableOnly       *bool        `json:"require_revocable_links"`
	ShareAttachedFiles  *bool        `json:"share_attached_files"`
}

func (s Settings) check() error {
	var fields validate.Fields
	Choice{Visibility: s.Visibility, Naming: s.Naming, Folder: s.Folder, DatePattern: s.DatePattern}.Check(&fields)
	checkLifetime(&fields, "default_expires_in_seconds", s.DefaultExpiry)
	checkLifetime(&fields, "max_expires_in_seconds", s.MaxExpiry)
	if s.DefaultBucketID != nil && !validate.UUID(*s.DefaultBucketID) {
		fields.Add("default_bucket_id", "must be a bucket ID")
	}
	return fields.Err()
}

func (s Settings) checkLevel(ofProject, ofBucket bool) error {
	bucketOwn := Settings{ShareAttachedFiles: s.ShareAttachedFiles}
	switch {
	case ofBucket && s != bucketOwn:
		return problem.InvalidField("share_attached_files", "is the only sharing setting of a bucket")
	case ofProject && s.ProjectsMayOverride != nil:
		return problem.InvalidField("projects_may_override", "is a setting of the organization")
	case !ofProject && s.ShareAttachedFiles != nil:
		return problem.InvalidField("share_attached_files", "is a setting of a project or a bucket")
	}
	return nil
}

type Source string

const (
	fromParcel       Source = "default"
	fromOrganization Source = "organization"
	fromProject      Source = "project"
	fromBucket       Source = "bucket"
	fromAPIKey       Source = "api_key"
)

type Effective struct {
	DefaultBucketID     *string     `json:"default_bucket_id"`
	DefaultExpiry       Lifetime    `json:"default_expires_in_seconds"`
	MaxExpiry           Lifetime    `json:"max_expires_in_seconds"`
	Visibility          Visibility  `json:"visibility"`
	RequirePassword     bool        `json:"require_password"`
	Naming              Naming      `json:"naming"`
	Folder              string      `json:"folder"`
	DatePattern         DatePattern `json:"date_pattern"`
	ProjectsMayOverride bool        `json:"projects_may_override"`
	MembersMayOverride  bool        `json:"members_may_override"`
	RevocableOnly       bool        `json:"require_revocable_links"`
	ShareAttachedFiles  bool        `json:"share_attached_files"`

	Sources map[string]Source `json:"-"`

	longest Lifetime
}

func pick[T any](e *Effective, name string, fallback T, organization, project *T) T {
	switch {
	case project != nil:
		e.Sources[name] = fromProject
		return *project
	case organization != nil:
		e.Sources[name] = fromOrganization
		return *organization
	}
	e.Sources[name] = fromParcel
	return fallback
}

func Resolve(organization, project Settings) Effective {
	e := Effective{Sources: map[string]Source{}}
	e.ProjectsMayOverride = pick(&e, "projects_may_override", true, organization.ProjectsMayOverride, nil)
	if !e.ProjectsMayOverride {
		project.DefaultExpiry, project.Visibility, project.Naming, project.Folder, project.DatePattern = nil, nil, nil, nil, nil
	}

	e.MaxExpiry = pick(&e, "max_expires_in_seconds", standard, organization.MaxExpiry, nil)
	if own := project.MaxExpiry; own != nil && e.MaxExpiry.exceeds(*own) {
		e.MaxExpiry, e.Sources["max_expires_in_seconds"] = *own, fromProject
	}
	e.RequirePassword = pick(&e, "require_password", false, organization.RequirePassword, nil)
	if own := project.RequirePassword; own != nil && *own && !e.RequirePassword {
		e.RequirePassword, e.Sources["require_password"] = true, fromProject
	}
	e.MembersMayOverride = pick(&e, "members_may_override", true, organization.MembersMayOverride, nil)
	if own := project.MembersMayOverride; own != nil && !*own && e.MembersMayOverride {
		e.MembersMayOverride, e.Sources["members_may_override"] = false, fromProject
	}
	e.RevocableOnly = pick(&e, "require_revocable_links", false, organization.RevocableOnly, nil)
	if own := project.RevocableOnly; own != nil && *own && !e.RevocableOnly {
		e.RevocableOnly, e.Sources["require_revocable_links"] = true, fromProject
	}
	e.ShareAttachedFiles = pick(&e, "share_attached_files", false, nil, project.ShareAttachedFiles)

	if bucket := pick(&e, "default_bucket_id", "", organization.DefaultBucketID, project.DefaultBucketID); bucket != "" {
		e.DefaultBucketID = &bucket
	}
	e.Naming = pick(&e, "naming", Random, organization.Naming, project.Naming)
	e.Folder = pick(&e, "folder", "", organization.Folder, project.Folder)
	e.DatePattern = pick(&e, "date_pattern", noDate, organization.DatePattern, project.DatePattern)
	e.DefaultExpiry = pick(&e, "default_expires_in_seconds", standard, organization.DefaultExpiry, project.DefaultExpiry)
	if e.DefaultExpiry.exceeds(e.MaxExpiry) {
		e.DefaultExpiry, e.Sources["default_expires_in_seconds"] = e.MaxExpiry, e.Sources["max_expires_in_seconds"]
	}
	e.Visibility = pick(&e, "visibility", Public, organization.Visibility, project.Visibility)
	if e.RequirePassword && e.Visibility == Public {
		e.Visibility, e.Sources["visibility"] = Password, e.Sources["require_password"]
	}
	if e.longest = e.MaxExpiry; !e.MembersMayOverride {
		e.longest = e.DefaultExpiry
	}
	return e
}

func (e Effective) ForKey(own *Lifetime) Effective {
	if own == nil {
		return e
	}
	lifetime, source := *own, fromAPIKey
	if lifetime.exceeds(e.longest) {
		lifetime, source = e.longest, e.Sources["max_expires_in_seconds"]
		if !e.MembersMayOverride {
			source = e.Sources["default_expires_in_seconds"]
		}
	}
	e.Sources = maps.Clone(e.Sources)
	e.DefaultExpiry, e.Sources["default_expires_in_seconds"] = lifetime, source
	return e
}

func (e Effective) forBucket(bucket Settings) Effective {
	if own := bucket.ShareAttachedFiles; own != nil {
		e.ShareAttachedFiles, e.Sources["share_attached_files"] = *own, fromBucket
	}
	return e
}

func (e Effective) mostOpen() Visibility {
	switch {
	case !e.MembersMayOverride:
		return e.Visibility
	case e.RequirePassword:
		return Password
	}
	return Public
}

type violations []problem.Field

func (v *violations) add(field, detail string) {
	*v = append(*v, problem.Field{Field: field, Detail: detail})
}

func (v violations) err() error {
	if len(v) == 0 {
		return nil
	}
	return &problem.Error{
		Status: http.StatusUnprocessableEntity, Code: "share_policy_violation", Fields: v,
		Detail: "The sharing settings do not allow this: " + v[0].Field + " " + v[0].Detail + ".",
	}
}

func (v *violations) checkLifetime(field string, l, limit Lifetime) {
	if l.exceeds(limit) {
		v.add(field, tooLong(limit))
	}
}

func tooLong(limit Lifetime) string {
	return fmt.Sprintf("must end the link after at most %s", limit)
}

func (v *violations) checkOpenness(field string, asked, most Visibility) {
	switch {
	case !asked.opener(most):
	case most == Password:
		v.add(field, "must protect the link with a password")
	default:
		v.add(field, "must be members, because share links are turned off")
	}
}

type Link struct {
	CreatedAt time.Time
	ExpiresAt *time.Time
	Protected bool
}

func (e Effective) CheckNew(l Link) error {
	var v violations
	v.checkEnd(e.longest, l.CreatedAt, l.ExpiresAt)
	v.checkProtection(e.mostOpen(), l.Protected)
	return v.err()
}

func (e Effective) CheckChange(before, after Link) error {
	var v violations
	if later(before.ExpiresAt, after.ExpiresAt) {
		v.checkEnd(e.longest, before.CreatedAt, after.ExpiresAt)
	}
	if before.Protected && !after.Protected {
		v.checkProtection(e.mostOpen(), false)
	}
	return v.err()
}

func later(before, after *time.Time) bool {
	return before != nil && (after == nil || after.After(*before))
}

func (v *violations) checkEnd(limit Lifetime, start time.Time, end *time.Time) {
	if latest := limit.From(start.Add(clockSkew)); latest != nil && (end == nil || end.After(*latest)) {
		v.add("expires_at", tooLong(limit))
	}
}

func (v *violations) checkProtection(most Visibility, protected bool) {
	asked, field := Public, "password"
	if protected {
		asked = Password
	}
	if most == Members {
		field = "visibility"
	}
	v.checkOpenness(field, asked, most)
}

func (e Effective) Apply(c Choice, protected bool) (Effective, error) {
	var v violations
	asked := e.Visibility
	switch {
	case c.Visibility != nil:
		asked = *c.Visibility
	case protected:
		asked = Password
	}
	if protected && asked == Public {
		asked = Password
	}
	v.checkOpenness("visibility", asked, e.mostOpen())
	if asked == Password && !protected {
		v.add("password", "is required, because this link must have one")
	}
	if c.Expiry != nil {
		v.checkLifetime("expires_in_seconds", *c.Expiry, e.longest)
		e.DefaultExpiry = *c.Expiry
	}
	e.Visibility = asked
	e.Naming = follow(&v, e.MembersMayOverride, "naming", e.Naming, c.Naming)
	e.Folder = follow(&v, e.MembersMayOverride, "folder", e.Folder, c.Folder)
	e.DatePattern = follow(&v, e.MembersMayOverride, "date_pattern", e.DatePattern, c.DatePattern)
	return e, v.err()
}

func follow[T ~string](v *violations, mayOverride bool, field string, fallback T, asked *T) T {
	if asked == nil || *asked == fallback {
		return fallback
	}
	if !mayOverride {
		v.add(field, fmt.Sprintf("must stay %q", fallback))
	}
	return *asked
}

func LinksOff() error {
	return violations{{Field: "visibility", Detail: "must be public or password, because files here are for members unless a link is asked for"}}.err()
}
