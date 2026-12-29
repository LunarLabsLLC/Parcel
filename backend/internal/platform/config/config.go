package config

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Secret string

func (Secret) String() string       { return "[redacted]" }
func (Secret) LogValue() slog.Value { return slog.StringValue("[redacted]") }
func (s Secret) Reveal() string     { return string(s) }

type Registration string

const (
	RegistrationOpen       Registration = "open"
	RegistrationInviteOnly Registration = "invite_only"
)

type StorageDriver string

const (
	StorageFilesystem StorageDriver = "filesystem"
	StorageS3         StorageDriver = "s3"
)

type Config struct {
	HTTPAddr          string
	MetricsAddr       string
	PublicURL         *url.URL
	ContentURL        *url.URL
	S3APIURL          *url.URL
	AllowedHosts      []string
	TrustedProxies    []netip.Prefix
	DatabaseURL       Secret
	DatabaseMaxConns  int32
	SecretKey         Secret
	PreviousSecretKey Secret
	Registration      Registration
	SetupToken        Secret
	SessionTTL        time.Duration
	MaxUploadBytes    int64
	RateLimit         float64
	LogLevel          slog.Level
	LogFormat         string
	Storage           Storage
	Moderation        Moderation
	Attachments       Attachments
	OIDCPrivate       []string

	OrganizationQuota       Quota
	PersonalQuota           Quota
	QuotaNotices            []int32
	OrganizationsPerAccount int
}

type Quota struct {
	Bytes   int64
	Objects int64
}

type Attachments struct {
	TrustedEndpoints []string
	OnlyTrusted      bool
}

type Moderation struct {
	PublicExposure       string
	AttestationPermitted bool
	ClamAVAddr           string
	ClamAVMaxBytes       int64
	HashListFile         string
	HashProvider         string
}

type Storage struct {
	Driver   StorageDriver
	Path     string
	SpoolDir string
	S3       S3
}

type S3 struct {
	Endpoint     string
	Region       string
	Bucket       string
	Prefix       string
	AccessKey    string
	SecretKey    Secret
	UsePathStyle bool
}

func (c Config) MissingForOpenRegistration() []string {
	missing := []string{}
	if c.Registration != RegistrationOpen {
		return missing
	}
	if c.OrganizationQuota.Bytes == 0 {
		missing = append(missing, "PARCEL_ORGANIZATION_QUOTA_BYTES")
	}
	if c.OrganizationQuota.Objects == 0 {
		missing = append(missing, "PARCEL_ORGANIZATION_QUOTA_OBJECTS")
	}
	return missing
}

func (c Config) EffectiveRegistration() Registration {
	if len(c.MissingForOpenRegistration()) > 0 {
		return RegistrationInviteOnly
	}
	return c.Registration
}

func (c Config) ContentIsolated() bool {
	return c.ContentURL.Host != c.PublicURL.Host
}

func (c Config) IsolatedContentOrigin() string {
	if !c.ContentIsolated() {
		return ""
	}
	return c.ContentURL.String()
}

func (c Config) SecureCookies() bool {
	return c.PublicURL.Scheme == "https"
}

func (c Config) SecureContent() bool {
	return secure(c.ContentURL)
}

func secure(u *url.URL) bool {
	host := u.Hostname()
	ip, err := netip.ParseAddr(host)
	return u.Scheme == "https" || host == "localhost" || err == nil && ip.IsLoopback()
}

const minSecretKeyLength = 32

func Load(lookup func(string) (string, bool)) (Config, error) {
	l := &loader{lookup: lookup}
	c := Config{
		HTTPAddr:          l.str("PARCEL_HTTP_ADDR", ":8080"),
		MetricsAddr:       l.str("PARCEL_METRICS_ADDR", "127.0.0.1:9090"),
		PublicURL:         l.origin("PARCEL_PUBLIC_URL", "http://localhost:8080"),
		AllowedHosts:      l.list("PARCEL_ALLOWED_HOSTS"),
		TrustedProxies:    l.prefixes("PARCEL_TRUSTED_PROXIES"),
		DatabaseURL:       l.secret("PARCEL_DATABASE_URL"),
		DatabaseMaxConns:  int32(l.integer("PARCEL_DATABASE_MAX_CONNS", 20, 2, 1000)),
		SecretKey:         l.secret("PARCEL_SECRET_KEY"),
		PreviousSecretKey: l.secret("PARCEL_SECRET_KEY_PREVIOUS"),
		Registration:      Registration(l.oneOf("PARCEL_REGISTRATION", string(RegistrationInviteOnly), string(RegistrationOpen))),
		SetupToken:        l.secret("PARCEL_SETUP_TOKEN"),
		SessionTTL:        l.duration("PARCEL_SESSION_TTL", 14*24*time.Hour, 10*time.Minute, 90*24*time.Hour),
		MaxUploadBytes:    l.integer("PARCEL_MAX_UPLOAD_BYTES", 5<<30, 1<<20, 5<<30),
		RateLimit:         float64(l.integer("PARCEL_RATE_LIMIT_PER_SECOND", 100, 1, 100000)),
		LogLevel:          l.level("PARCEL_LOG_LEVEL"),
		LogFormat:         l.oneOf("PARCEL_LOG_FORMAT", "json", "text"),

		OrganizationQuota:       l.quota("PARCEL_ORGANIZATION_QUOTA", Quota{}),
		QuotaNotices:            l.percentages("PARCEL_QUOTA_NOTICE_PERCENTAGES", 75, 90, 100),
		OrganizationsPerAccount: int(l.integer("PARCEL_ORGANIZATIONS_PER_ACCOUNT", 5, 0, 10_000)),
	}
	c.PersonalQuota = l.quota("PARCEL_PERSONAL_QUOTA", c.OrganizationQuota)
	c.ContentURL = c.PublicURL
	if l.str("PARCEL_CONTENT_URL", "") != "" {
		c.ContentURL = l.origin("PARCEL_CONTENT_URL", "")
	}
	if l.str("PARCEL_S3_API_URL", "") != "" {
		c.S3APIURL = l.origin("PARCEL_S3_API_URL", "")
		if slices.ContainsFunc(c.S3Hosts(), func(host string) bool { return slices.Contains(c.Hosts(), host) }) {
			l.fail("PARCEL_S3_API_URL", "needs its own host name, different from PARCEL_PUBLIC_URL, PARCEL_CONTENT_URL and PARCEL_ALLOWED_HOSTS")
		}
	}
	if c.DatabaseURL == "" {
		l.fail("PARCEL_DATABASE_URL", "is required")
	}
	if len(c.SecretKey) < minSecretKeyLength {
		l.fail("PARCEL_SECRET_KEY", fmt.Sprintf("is required and needs at least %d characters; generate one with `openssl rand -hex 32`", minSecretKeyLength))
	}
	if c.PreviousSecretKey != "" && len(c.PreviousSecretKey) < minSecretKeyLength {
		l.fail("PARCEL_SECRET_KEY_PREVIOUS", fmt.Sprintf("needs at least %d characters", minSecretKeyLength))
	}
	if c.SetupToken != "" && len(c.SetupToken) < 16 {
		l.fail("PARCEL_SETUP_TOKEN", "needs at least 16 characters")
	}
	c.Storage = l.storage()
	c.Moderation = l.moderation()
	c.Attachments = l.attachments()
	c.OIDCPrivate = l.origins("PARCEL_OIDC_PRIVATE_ORIGINS", "https://id.example.internal")
	for _, origin := range c.OIDCPrivate {
		if u, _ := ParseOrigin(origin); !secure(u) {
			l.fail("PARCEL_OIDC_PRIVATE_ORIGINS", "needs https, except on a loopback address")
		}
	}
	return c, errors.Join(l.errs...)
}

type loader struct {
	lookup func(string) (string, bool)
	errs   []error
}

func (l *loader) fail(name, reason string) {
	l.errs = append(l.errs, fmt.Errorf("%s %s", name, reason))
}

func (l *loader) str(name, fallback string) string {
	if v, ok := l.lookup(name); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}

func (l *loader) secret(name string) Secret {
	value := l.str(name, "")
	path := l.str(name+"_FILE", "")
	if path == "" {
		return Secret(value)
	}
	if value != "" {
		l.fail(name, "and "+name+"_FILE are both set; use one")
		return ""
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		l.fail(name+"_FILE", "cannot be read: "+err.Error())
		return ""
	}
	return Secret(strings.TrimSpace(string(raw)))
}

func (l *loader) oneOf(name, fallback string, others ...string) string {
	v := l.str(name, fallback)
	allowed := append([]string{fallback}, others...)
	if !slices.Contains(allowed, v) {
		l.fail(name, "must be one of "+strings.Join(allowed, ", "))
	}
	return v
}

func (l *loader) integer(name string, fallback, low, high int64) int64 {
	raw := l.str(name, "")
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v < low || v > high {
		l.fail(name, fmt.Sprintf("must be a whole number from %d to %d", low, high))
		return fallback
	}
	return v
}

func (l *loader) quota(name string, fallback Quota) Quota {
	return Quota{
		Bytes:   l.integer(name+"_BYTES", fallback.Bytes, 1, math.MaxInt64),
		Objects: l.integer(name+"_OBJECTS", fallback.Objects, 1, math.MaxInt64),
	}
}

func (l *loader) percentages(name string, fallback ...int32) []int32 {
	found := []int32{100}
	for _, item := range l.list(name) {
		percent, err := strconv.ParseInt(item, 10, 32)
		if err != nil || percent < 1 || percent > 100 {
			l.fail(name, "must be whole numbers from 1 to 100, such as 75,90,100")
			return fallback
		}
		found = append(found, int32(percent))
	}
	if len(found) == 1 {
		return fallback
	}
	slices.Sort(found)
	return slices.Compact(found)
}

func (l *loader) boolean(name string, fallback bool) bool {
	raw := l.str(name, "")
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		l.fail(name, "must be true or false")
	}
	return v
}

func (l *loader) duration(name string, fallback, low, high time.Duration) time.Duration {
	raw := l.str(name, "")
	if raw == "" {
		return fallback
	}
	v, err := time.ParseDuration(raw)
	if err != nil || v < low || v > high {
		l.fail(name, fmt.Sprintf("must be a duration from %s to %s, such as 24h", low, high))
		return fallback
	}
	return v
}

func (l *loader) level(name string) slog.Level {
	var level slog.Level
	if err := level.UnmarshalText([]byte(l.str(name, "info"))); err != nil {
		l.fail(name, "must be debug, info, warn or error")
	}
	return level
}

func (l *loader) origin(name, fallback string) *url.URL {
	u, valid := ParseOrigin(l.str(name, fallback))
	if !valid {
		l.fail(name, "must be an origin such as https://parcel.example.com, without a path")
		return &url.URL{Scheme: "http", Host: "invalid"}
	}
	return u
}

func ParseOrigin(raw string) (*url.URL, bool) {
	u, err := url.Parse(raw)
	valid := err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" &&
		(u.Path == "" || u.Path == "/") && u.RawQuery == "" && u.Fragment == "" && u.User == nil
	if !valid {
		return nil, false
	}
	return &url.URL{Scheme: u.Scheme, Host: strings.ToLower(u.Host)}, true
}

func (l *loader) attachments() Attachments {
	return Attachments{
		OnlyTrusted:      l.oneOf("PARCEL_ATTACH_ENDPOINTS", "trusted", "public") == "trusted",
		TrustedEndpoints: l.origins("PARCEL_ATTACH_TRUSTED_ENDPOINTS", "https://s3.example.com"),
	}
}

func (l *loader) origins(name, example string) []string {
	var out []string
	for i, item := range l.list(name) {
		origin, valid := ParseOrigin(item)
		if !valid {
			l.fail(name, fmt.Sprintf("has an entry, number %d, that is not an origin such as %s", i+1, example))
			continue
		}
		out = append(out, origin.String())
	}
	return out
}

func (l *loader) list(name string) []string {
	var out []string
	for item := range strings.SplitSeq(l.str(name, ""), ",") {
		if item = strings.ToLower(strings.TrimSpace(item)); item != "" {
			out = append(out, item)
		}
	}
	return out
}

func (l *loader) prefixes(name string) []netip.Prefix {
	var out []netip.Prefix
	for _, item := range l.list(name) {
		if addr, err := netip.ParseAddr(item); err == nil {
			out = append(out, netip.PrefixFrom(addr, addr.BitLen()))
			continue
		}
		prefix, err := netip.ParsePrefix(item)
		if err != nil {
			l.fail(name, fmt.Sprintf("has %q, which is not an IP address or CIDR range", item))
			continue
		}
		out = append(out, prefix.Masked())
	}
	return out
}

func (l *loader) storage() Storage {
	s := Storage{
		Driver:   StorageDriver(l.oneOf("PARCEL_STORAGE_DRIVER", string(StorageFilesystem), string(StorageS3))),
		SpoolDir: l.str("PARCEL_SPOOL_DIR", os.TempDir()),
	}
	switch s.Driver {
	case StorageFilesystem:
		s.Path = l.str("PARCEL_STORAGE_PATH", "")
		if s.Path == "" || !filepath.IsAbs(s.Path) {
			l.fail("PARCEL_STORAGE_PATH", "must be an absolute directory path when PARCEL_STORAGE_DRIVER is filesystem")
		}
	case StorageS3:
		s.S3 = S3{
			Endpoint:     l.str("PARCEL_S3_ENDPOINT", ""),
			Region:       l.str("PARCEL_S3_REGION", "us-east-1"),
			Bucket:       l.str("PARCEL_S3_BUCKET", ""),
			Prefix:       strings.Trim(l.str("PARCEL_S3_PREFIX", ""), "/"),
			AccessKey:    l.str("PARCEL_S3_ACCESS_KEY_ID", ""),
			SecretKey:    l.secret("PARCEL_S3_SECRET_ACCESS_KEY"),
			UsePathStyle: l.boolean("PARCEL_S3_PATH_STYLE", false),
		}
		if s.S3.Bucket == "" {
			l.fail("PARCEL_S3_BUCKET", "is required when PARCEL_STORAGE_DRIVER is s3")
		}
		if (s.S3.AccessKey == "") != (s.S3.SecretKey == "") {
			l.fail("PARCEL_S3_ACCESS_KEY_ID", "and PARCEL_S3_SECRET_ACCESS_KEY must be set together")
		}
		if s.S3.Endpoint != "" {
			if u, err := url.Parse(s.S3.Endpoint); err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
				l.fail("PARCEL_S3_ENDPOINT", "must be an http or https URL")
			}
		}
	}
	return s
}

func (l *loader) moderation() Moderation {
	m := Moderation{
		PublicExposure:       l.str("PARCEL_PUBLIC_EXPOSURE", ""),
		AttestationPermitted: l.oneOf("PARCEL_CLOUDFLARE_ATTESTATION", "forbidden", "permitted") == "permitted",
		ClamAVAddr:           l.str("PARCEL_CLAMAV_ADDR", ""),
		ClamAVMaxBytes:       l.integer("PARCEL_CLAMAV_MAX_BYTES", 100<<20, 1<<20, 2<<30-1),
		HashListFile:         l.str("PARCEL_HASH_LIST_FILE", ""),
		HashProvider:         l.oneOf("PARCEL_HASH_PROVIDER", "none", "photodna", "cloudflare_csam"),
	}
	if !slices.Contains([]string{"", "allowed", "requires_hash_scanner", "disabled"}, m.PublicExposure) {
		l.fail("PARCEL_PUBLIC_EXPOSURE", "must be allowed, requires_hash_scanner or disabled")
	}
	if m.ClamAVAddr != "" {
		if _, _, err := net.SplitHostPort(m.ClamAVAddr); err != nil {
			l.fail("PARCEL_CLAMAV_ADDR", "must be a host and port such as clamav:3310")
		}
	}
	return m
}

func (c Config) Hosts() []string {
	return withoutDefaultPorts(append([]string{c.PublicURL.Host, c.ContentURL.Host}, c.AllowedHosts...))
}

func (c Config) S3Hosts() []string {
	if c.S3APIURL == nil {
		return nil
	}
	return withoutDefaultPorts([]string{c.S3APIURL.Host})
}

func withoutDefaultPorts(hosts []string) []string {
	for _, host := range slices.Clone(hosts) {
		if name, port, err := net.SplitHostPort(host); err == nil && (port == "80" || port == "443") {
			hosts = append(hosts, name)
		}
	}
	return hosts
}
