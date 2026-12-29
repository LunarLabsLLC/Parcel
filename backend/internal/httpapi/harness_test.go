package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/LunarLabsLLC/Parcel/backend/internal/app"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/config"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database/databasetest"
	"github.com/LunarLabsLLC/Parcel/backend/internal/shares/settings"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
	"github.com/LunarLabsLLC/Parcel/packages/contracts"
)

const (
	appOrigin     = "http://parcel.test"
	contentOrigin = "https://content.test"
	s3Origin      = "http://s3.test"
	setupToken    = "setup-token-for-tests"
	secret        = "correct horse battery"
)

type instance struct {
	t      *testing.T
	env    map[string]string
	app    *app.App
	pool   *pgxpool.Pool
	server *httptest.Server
	files  string
	logs   *syncBuffer
	links  linkPolicy
	wrap   func(storage.Driver) storage.Driver
	people atomic.Int64
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func start(t *testing.T, overrides ...string) *instance {
	t.Helper()
	in := &instance{t: t, pool: databasetest.New(t), files: t.TempDir(), logs: &syncBuffer{}}
	in.env = map[string]string{
		"PARCEL_PUBLIC_URL":            appOrigin,
		"PARCEL_CONTENT_URL":           contentOrigin,
		"PARCEL_S3_API_URL":            s3Origin,
		"PARCEL_TRUSTED_PROXIES":       "127.0.0.0/8",
		"PARCEL_DATABASE_URL":          "postgres://unused",
		"PARCEL_SECRET_KEY":            strings.Repeat("k", 32),
		"PARCEL_REGISTRATION":          "open",
		"PARCEL_SETUP_TOKEN":           setupToken,
		"PARCEL_RATE_LIMIT_PER_SECOND": "100000",
		"PARCEL_STORAGE_PATH":          in.files,
		"PARCEL_PUBLIC_EXPOSURE":       "allowed",

		"PARCEL_ORGANIZATION_QUOTA_BYTES":   "1125899906842624",
		"PARCEL_ORGANIZATION_QUOTA_OBJECTS": "1000000000",
	}
	in.boot(overrides...)
	t.Cleanup(func() {
		if t.Failed() {
			for line := range strings.Lines(in.logs.String()) {
				if strings.Contains(line, `"level":"ERROR"`) {
					t.Log(line)
				}
			}
		}
	})
	return in
}

type linkPolicy struct {
	settings *settings.Store
	rules    atomic.Pointer[buckets.LinkRules]
}

func (l *linkPolicy) LinkRules(ctx context.Context, orgID, projectID, bucketID string) (buckets.LinkRules, error) {
	if rules := l.rules.Load(); rules != nil {
		return *rules, nil
	}
	return l.settings.LinkRules(ctx, orgID, projectID, bucketID)
}

func (in *instance) rule(rules buckets.LinkRules) { in.links.rules.Store(&rules) }

func (in *instance) boot(overrides ...string) {
	t := in.t
	t.Helper()
	if in.server != nil {
		in.server.Close()
	}
	for _, pair := range overrides {
		name, value, _ := strings.Cut(pair, "=")
		in.env[name] = value
	}
	cfg, err := config.Load(func(name string) (string, bool) { v, ok := in.env[name]; return v, ok })
	if err != nil {
		t.Fatal(err)
	}
	driver, err := app.OpenStorage(t.Context(), cfg.Storage)
	if err != nil {
		t.Fatal(err)
	}
	if in.wrap != nil {
		driver = in.wrap(driver)
	}
	log := slog.New(slog.NewJSONHandler(in.logs, nil))
	in.links.settings = settings.NewStore(in.pool)
	if in.app, err = app.Build(t.Context(), cfg, in.pool, driver, &in.links, log, prometheus.NewRegistry()); err != nil {
		t.Fatal(err)
	}
	in.server = httptest.NewServer(in.app.API.Handler())
	t.Cleanup(in.server.Close)
}

type client struct {
	in     *instance
	http   *http.Client
	ip     string
	apiKey string
	userID string
	email  string
}

func (in *instance) visitor() *client {
	jar, err := cookiejar.New(nil)
	if err != nil {
		in.t.Fatal(err)
	}
	dial := func(ctx context.Context, network, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, network, in.server.Listener.Addr().String())
	}
	number := in.people.Add(1)
	return &client{in: in, ip: fmt.Sprintf("203.0.%d.%d", number/250, number%250+1), http: &http.Client{
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport:     &http.Transport{DialContext: dial, DialTLSContext: dial, ExpectContinueTimeout: time.Minute},
	}}
}

func (in *instance) keyClient(token string) *client {
	c := in.visitor()
	c.apiKey = token
	return c
}

func (in *instance) register(name string, fields object) *client {
	in.t.Helper()
	c := in.visitor()
	c.email = name + "@example.test"
	body := object{"email": c.email, "password": secret, "name": name}
	for k, v := range fields {
		body[k] = v
	}
	c.userID = c.want(201, "POST", "/auth/register", body).str("user.id")
	return c
}

func (in *instance) firstAccount() *client {
	in.t.Helper()
	return in.register("admin", object{"setup_token": setupToken})
}

type object map[string]any

type response struct {
	t *testing.T
	*http.Response
	body []byte
}

func (r response) str(path string) string {
	r.t.Helper()
	value := r.value(path)
	text, ok := value.(string)
	if !ok {
		r.t.Fatalf("%s is %v, not a string", path, value)
	}
	return text
}

func (r response) value(path string) any {
	r.t.Helper()
	var current any
	if err := json.Unmarshal(r.body, &current); err != nil {
		r.t.Fatalf("response is not JSON: %v: %s", err, r.body)
	}
	for step := range strings.SplitSeq(path, ".") {
		switch node := current.(type) {
		case map[string]any:
			next, ok := node[step]
			if !ok {
				r.t.Fatalf("%s is missing from %s", path, r.body)
			}
			current = next
		case []any:
			i, err := strconv.Atoi(step)
			if err != nil || i >= len(node) {
				r.t.Fatalf("%s is missing from %s", path, r.body)
			}
			current = node[i]
		default:
			r.t.Fatalf("%s is missing from %s", path, r.body)
		}
	}
	return current
}

func (r response) items(path, field string) []string {
	r.t.Helper()
	list, ok := r.value(path).([]any)
	if !ok {
		r.t.Fatalf("%s is not a list in %s", path, r.body)
	}
	out := make([]string, len(list))
	for i := range list {
		if out[i], ok = list[i].(string); !ok {
			out[i] = r.str(fmt.Sprintf("%s.%d.%s", path, i, field))
		}
	}
	return out
}

func (c *client) request(method, target string, body io.Reader, headers ...string) *http.Request {
	c.in.t.Helper()
	if strings.HasPrefix(target, "/") {
		target = c.in.env["PARCEL_PUBLIC_URL"] + httpapi.Prefix + target
	}
	req, err := http.NewRequestWithContext(c.in.t.Context(), method, target, body)
	if err != nil {
		c.in.t.Fatal(err)
	}
	req.Header.Set("X-Forwarded-For", c.ip)
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	for _, header := range headers {
		name, value, _ := strings.Cut(header, ": ")
		if name == "Host" {
			req.Host = value
			continue
		}
		req.Header.Set(name, value)
	}
	return req
}

func (c *client) send(method, target string, body any, headers ...string) response {
	t := c.in.t
	t.Helper()
	var raw []byte
	var stream io.Reader
	switch b := body.(type) {
	case nil:
	case []byte:
		raw, stream = b, bytes.NewReader(b)
	case string:
		raw, stream = []byte(b), strings.NewReader(b)
	case io.Reader:
		stream = b
	default:
		encoded, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}
		raw, stream = encoded, bytes.NewReader(encoded)
		headers = append([]string{"Content-Type: application/json"}, headers...)
	}
	req := c.request(method, target, stream, headers...)
	res, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	received, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read %s %s: %v", method, target, err)
	}
	r := response{t: t, Response: res, body: received}
	if strings.HasPrefix(req.URL.Path, httpapi.Prefix+"/") {
		checkContract(t, req, raw, r)
	}
	return r
}

func (c *client) want(status int, method, target string, body any, headers ...string) response {
	c.in.t.Helper()
	r := c.send(method, target, body, headers...)
	if r.StatusCode != status {
		c.in.t.Fatalf("%s %s = %d, want %d: %s", method, target, r.StatusCode, status, r.body)
	}
	return r
}

func (c *client) refused(status int, code, method, target string, body any, headers ...string) response {
	c.in.t.Helper()
	r := c.send(method, target, body, headers...)
	var p struct{ Code string }
	_ = json.Unmarshal(r.body, &p)
	if r.StatusCode != status || p.Code != code {
		c.in.t.Errorf("%s %s = %d %s, want %d %s: %s", method, target, r.StatusCode, p.Code, status, code, r.body)
	}
	return r
}

func (c *client) limited(target string, body any) {
	c.in.t.Helper()
	for range 30 {
		if c.send("POST", target, body).StatusCode == http.StatusTooManyRequests {
			return
		}
	}
	c.in.t.Errorf("POST %s is not limited", target)
}

type contract struct {
	doc    *openapi3.T
	router routers.Router
}

var spec = sync.OnceValues(func() (contract, error) {
	doc, err := openapi3.NewLoader().LoadFromData(contracts.OpenAPI)
	if err != nil {
		return contract{}, err
	}
	if err := doc.Validate(context.Background()); err != nil {
		return contract{}, err
	}
	router, err := gorillamux.NewRouter(doc)
	return contract{doc: doc, router: router}, err
})

func loadSpec(t *testing.T) contract {
	t.Helper()
	c, err := spec()
	if err != nil {
		t.Fatalf("openapi.yaml is not valid: %v", err)
	}
	return c
}

func checkContract(t *testing.T, sent *http.Request, body []byte, r response) {
	t.Helper()
	req := sent.Clone(context.WithoutCancel(sent.Context()))
	req.Body = io.NopCloser(bytes.NewReader(body))
	route, params, err := loadSpec(t).router.FindRoute(req)
	if err != nil {
		return
	}
	binary := strings.HasSuffix(route.Path, "/content") || strings.HasSuffix(route.Path, "/parts/{part_number}") || strings.HasSuffix(route.Path, "/{bucket}/shares")
	input := &openapi3filter.RequestValidationInput{Request: req, PathParams: params, Route: route, Options: &openapi3filter.Options{
		AuthenticationFunc: openapi3filter.NoopAuthenticationFunc, IncludeResponseStatus: true, ExcludeRequestBody: binary,
	}}
	if r.StatusCode < 300 {
		if err := openapi3filter.ValidateRequest(req.Context(), input); err != nil {
			t.Errorf("%s %s was accepted but breaks the contract: %v", sent.Method, route.Path, err)
		}
	}
	output := &openapi3filter.ResponseValidationInput{RequestValidationInput: input, Status: r.StatusCode, Header: r.Header, Options: input.Options}
	if binary && sent.Method == http.MethodGet && r.StatusCode < 400 {
		output.Options = &openapi3filter.Options{IncludeResponseStatus: true, ExcludeResponseBody: true}
	}
	if err := openapi3filter.ValidateResponse(req.Context(), output.SetBodyBytes(r.body)); err != nil && sent.Method != http.MethodHead {
		t.Errorf("%s %s returned %d, which breaks the contract: %v\n%s", sent.Method, route.Path, r.StatusCode, err, r.body)
	}
}

type tenant struct {
	*client
	org, project, bucket                                        string
	orgSlug                                                     string
	apiKeyID, apiKey, invitationID, upload, member              string
	shareID                                                     string
	s3KeyID                                                     string
	roleID, teamID, accessID, accountID, serviceID, serviceS3ID string
}

func (tn tenant) at(path string) string {
	return "/orgs/" + tn.org + "/projects/" + tn.project + "/buckets/" + tn.bucket + path
}

func (in *instance) tenant(name string) tenant {
	in.t.Helper()
	tn := tenant{client: in.register(name, nil), orgSlug: name + "-org"}
	tn.org = tn.want(201, "POST", "/orgs", object{"name": name + " Org", "slug": tn.orgSlug}).str("id")
	tn.project = tn.want(201, "POST", "/orgs/"+tn.org+"/projects", object{"name": "App", "slug": "app"}).str("id")
	tn.bucket = tn.want(201, "POST", "/orgs/"+tn.org+"/projects/"+tn.project+"/buckets", object{"name": "files", "visibility": "private"}).str("id")
	return tn
}

func (tn tenant) role(key string) string {
	tn.in.t.Helper()
	var list struct {
		Data []struct{ ID, Key string }
	}
	if err := json.Unmarshal(tn.want(200, "GET", "/orgs/"+tn.org+"/roles", nil).body, &list); err != nil {
		tn.in.t.Fatal(err)
	}
	for _, role := range list.Data {
		if role.Key == key {
			return role.ID
		}
	}
	tn.in.t.Fatalf("no role %s", key)
	return ""
}

func (tn tenant) invite(email, role string) string {
	tn.in.t.Helper()
	return tn.want(201, "POST", "/orgs/"+tn.org+"/invitations", object{"email": email, "role_id": tn.role(role)}).str("token")
}

func (tn tenant) join(name, role string) *client {
	tn.in.t.Helper()
	return tn.in.register(name, object{"invitation_token": tn.invite(name+"@example.test", role)})
}

func (tn tenant) key(scopes any, projectID any) (id, token string) {
	tn.in.t.Helper()
	r := tn.want(201, "POST", "/orgs/"+tn.org+"/api-keys", object{"name": "key", "scopes": scopes, "project_id": projectID, "expires_at": nil})
	return r.str("api_key.id"), r.str("token")
}

func (tn tenant) put(key, content string, headers ...string) {
	tn.in.t.Helper()
	r := tn.send("PUT", tn.at("/objects/content?key="+url.QueryEscape(key)), content, headers...)
	if r.StatusCode != 200 && r.StatusCode != 201 {
		tn.in.t.Fatalf("upload %s = %d: %s", key, r.StatusCode, r.body)
	}
}

func (in *instance) count(query string, args ...any) int {
	in.t.Helper()
	var n int
	if err := in.pool.QueryRow(in.t.Context(), query, args...).Scan(&n); err != nil {
		in.t.Fatal(err)
	}
	return n
}

func (in *instance) text(query string, args ...any) string {
	in.t.Helper()
	var value string
	if err := in.pool.QueryRow(in.t.Context(), query, args...).Scan(&value); err != nil {
		in.t.Fatal(err)
	}
	return value
}

func (in *instance) exec(query string, args ...any) {
	in.t.Helper()
	if _, err := in.pool.Exec(in.t.Context(), query, args...); err != nil {
		in.t.Fatal(err)
	}
}
