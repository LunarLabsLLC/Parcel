package httpapi_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func TestRoutesMatchContract(t *testing.T) {
	t.Parallel()
	in := start(t)
	doc := loadSpec(t).doc
	documented := map[string]*openapi3.Operation{}
	for path, item := range doc.Paths.Map() {
		for method, operation := range item.Operations() {
			documented[method+" "+path] = operation
		}
	}
	for _, route := range in.app.API.Routes() {
		name := route.Method + " " + route.Path
		operation := documented[name]
		delete(documented, name)
		if name == "GET /openapi.yaml" {
			continue
		}
		if operation == nil {
			t.Errorf("%s is served but not documented", name)
			continue
		}
		if got, want := permissionsOf(operation), permissionNames(route.Permissions); !slices.Equal(got, want) {
			t.Errorf("%s documents permissions %v but requires %v", name, got, want)
		}
		public := operation.Security != nil && len(*operation.Security) == 0
		if public != route.Public {
			t.Errorf("%s documents public=%v but serves public=%v", name, public, route.Public)
		}
		if session := operation.Security != nil && len(*operation.Security) == 1; session != route.SessionOnly {
			t.Errorf("%s documents session-only=%v but serves session-only=%v", name, session, route.SessionOnly)
		}
		if admin := operation.Extensions["x-parcel-instance-admin"] == true; admin != route.InstanceAdmin {
			t.Errorf("%s documents instance-admin=%v but serves instance-admin=%v", name, admin, route.InstanceAdmin)
		}
		var recent time.Duration
		switch {
		case operation.Extensions["x-parcel-fresh-sign-in"] == true:
			recent = authz.FreshSignIn
		case route.InstanceAdmin || operation.Extensions["x-parcel-recent-sign-in"] == true:
			recent = authz.RecentSignIn
		}
		if recent != route.RecentSignIn {
			t.Errorf("%s documents a sign-in from the last %v but asks for %v", name, recent, route.RecentSignIn)
		}
		if lead := operation.Extensions["x-parcel-team-lead"] == true; lead != route.TeamLead {
			t.Errorf("%s documents team-lead=%v but serves team-lead=%v", name, lead, route.TeamLead)
		}
		acceptsKey := slices.ContainsFunc(operation.Parameters, func(p *openapi3.ParameterRef) bool { return p.Value.Name == "Idempotency-Key" })
		if acceptsKey != route.Idempotent {
			t.Errorf("%s documents idempotency=%v but serves idempotency=%v", name, acceptsKey, route.Idempotent)
		}
	}
	for name := range documented {
		if method, path, _ := strings.Cut(name, " "); method != "HEAD" || !strings.HasSuffix(path, "/content") {
			t.Errorf("%s is documented but not served", name)
		}
	}
}

func permissionNames[T ~string](in []T) []string {
	out := []string{}
	for _, p := range in {
		out = append(out, string(p))
	}
	slices.Sort(out)
	return out
}

func permissionsOf(operation *openapi3.Operation) []string {
	switch value := operation.Extensions["x-parcel-permission"].(type) {
	case string:
		return []string{value}
	case []any:
		out := []string{}
		for _, v := range value {
			out = append(out, v.(string))
		}
		slices.Sort(out)
		return out
	}
	return []string{}
}

func TestContractIsServed(t *testing.T) {
	t.Parallel()
	in := start(t)
	r := in.visitor().want(200, "GET", "/openapi.yaml", nil)
	if !strings.HasPrefix(string(r.body), "openapi: 3.1") || r.Header.Get("Content-Type") != "application/yaml" {
		t.Errorf("unexpected document %q", r.Header.Get("Content-Type"))
	}
}

func TestUnmatchedPathsAndMethods(t *testing.T) {
	t.Parallel()
	visitor := start(t).visitor()
	visitor.refused(404, "no_such_route", "GET", "/nothing/here", nil)
	r := visitor.refused(405, "method_not_allowed", "DELETE", "/auth/login", nil)
	if r.Header.Get("Allow") != "POST" {
		t.Errorf("Allow = %q", r.Header.Get("Allow"))
	}
	if r := visitor.refused(405, "method_not_allowed", "POST", "/auth/config", object{}); r.Header.Get("Allow") != "GET, HEAD" {
		t.Errorf("Allow = %q", r.Header.Get("Allow"))
	}
}
