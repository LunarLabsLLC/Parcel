package settings

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

func refusedFields(t *testing.T, err error) []string {
	t.Helper()
	if err == nil {
		return nil
	}
	var p *problem.Error
	if !errors.As(err, &p) || p.Status != 422 || p.Code != "share_policy_violation" {
		t.Fatalf("error = %v", err)
	}
	var out []string
	for _, field := range p.Fields {
		out = append(out, field.Field)
	}
	return out
}

func TestResolve(t *testing.T) {
	t.Parallel()
	type want struct {
		field  string
		value  any
		source Source
	}
	for name, tc := range map[string]struct {
		organization, project Settings
		want                  []want
	}{
		"nothing is set": {want: []want{
			{"default_expires_in_seconds", 30 * day, fromParcel}, {"max_expires_in_seconds", 30 * day, fromParcel}, {"visibility", Public, fromParcel},
			{"require_password", false, fromParcel}, {"naming", Random, fromParcel}, {"folder", "", fromParcel}, {"date_pattern", noDate, fromParcel},
			{"members_may_override", true, fromParcel},
		}},
		"the project wins": {
			organization: Settings{DefaultExpiry: new(day), Naming: new(Original), Folder: new("org")},
			project:      Settings{DefaultExpiry: new(hour), Folder: new("")},
			want:         []want{{"default_expires_in_seconds", hour, fromProject}, {"naming", Original, fromOrganization}, {"folder", "", fromProject}},
		},
		"a project cannot loosen a limit": {
			organization: Settings{MaxExpiry: new(day), RequirePassword: new(true), MembersMayOverride: new(false)},
			project:      Settings{MaxExpiry: new(Forever), RequirePassword: new(false), MembersMayOverride: new(true)},
			want:         []want{{"max_expires_in_seconds", day, fromOrganization}, {"require_password", true, fromOrganization}, {"members_may_override", false, fromOrganization}},
		},
		"a project can tighten a limit": {
			organization: Settings{MaxExpiry: new(Forever)},
			project:      Settings{MaxExpiry: new(day), RequirePassword: new(true), MembersMayOverride: new(false)},
			want: []want{
				{"max_expires_in_seconds", day, fromProject}, {"require_password", true, fromProject}, {"members_may_override", false, fromProject},
				{"default_expires_in_seconds", day, fromProject}, {"visibility", Password, fromProject},
			},
		},
		"a default above the limit": {
			organization: Settings{MaxExpiry: new(day), DefaultExpiry: new(Forever)},
			want:         []want{{"default_expires_in_seconds", day, fromOrganization}},
		},
		"permanent links by default": {
			organization: Settings{MaxExpiry: new(Forever), DefaultExpiry: new(Forever)},
			want:         []want{{"default_expires_in_seconds", Forever, fromOrganization}, {"max_expires_in_seconds", Forever, fromOrganization}},
		},
		"projects may not override": {
			organization: Settings{ProjectsMayOverride: new(false), Folder: new("org")},
			project:      Settings{DefaultExpiry: new(hour), Visibility: new(Members), Naming: new(Original), Folder: new("own"), MaxExpiry: new(day)},
			want: []want{
				{"default_expires_in_seconds", day, fromProject}, {"max_expires_in_seconds", day, fromProject},
				{"visibility", Public, fromParcel}, {"naming", Random, fromParcel}, {"folder", "org", fromOrganization},
			},
		},
		"members stay members under a password rule": {
			organization: Settings{RequirePassword: new(true), Visibility: new(Members)},
			want:         []want{{"visibility", Members, fromOrganization}},
		},
	} {
		e := Resolve(tc.organization, tc.project)
		got := map[string]any{
			"default_expires_in_seconds": e.DefaultExpiry, "max_expires_in_seconds": e.MaxExpiry, "visibility": e.Visibility, "require_password": e.RequirePassword,
			"naming": e.Naming, "folder": e.Folder, "date_pattern": e.DatePattern, "members_may_override": e.MembersMayOverride,
		}
		for _, w := range tc.want {
			if got[w.field] != w.value || e.Sources[w.field] != w.source {
				t.Errorf("%s: %s = %v from %s, want %v from %s", name, w.field, got[w.field], e.Sources[w.field], w.value, w.source)
			}
		}
	}
}

func TestForKey(t *testing.T) {
	t.Parallel()
	limited, open := Settings{MaxExpiry: new(7 * day), DefaultExpiry: new(day)}, Settings{MaxExpiry: new(Forever)}
	fixed := Settings{MaxExpiry: new(7 * day), DefaultExpiry: new(day), MembersMayOverride: new(false)}
	for name, tc := range map[string]struct {
		organization Settings
		own          *Lifetime
		want         Lifetime
		source       Source
	}{
		"no lifetime of its own": {limited, nil, day, fromOrganization},
		"shorter":                {limited, new(hour), hour, fromAPIKey},
		"longer than usual":      {limited, new(3 * day), 3 * day, fromAPIKey},
		"beyond the limit":       {limited, new(30 * day), 7 * day, fromOrganization},
		"permanent, not allowed": {limited, new(Forever), 7 * day, fromOrganization},
		"permanent, allowed":     {open, new(Forever), Forever, fromAPIKey},
		"defaults are fixed":     {fixed, new(3 * day), day, fromOrganization},
	} {
		rules := Resolve(tc.organization, Settings{})
		before := rules.Sources["default_expires_in_seconds"]
		if got := rules.ForKey(tc.own); got.DefaultExpiry != tc.want || got.Sources["default_expires_in_seconds"] != tc.source {
			t.Errorf("%s = %v from %s", name, got.DefaultExpiry, got.Sources["default_expires_in_seconds"])
		}
		if rules.Sources["default_expires_in_seconds"] != before {
			t.Errorf("%s: a key changed the rules of the project", name)
		}
	}
}

func TestApply(t *testing.T) {
	t.Parallel()
	free, fixed := Settings{MaxExpiry: new(7 * day), DefaultExpiry: new(day), Folder: new("shots")}, Settings{DefaultExpiry: new(day), Folder: new("shots"), MembersMayOverride: new(false)}
	locked, closed := Settings{RequirePassword: new(true)}, Settings{Visibility: new(Members), MembersMayOverride: new(false)}
	for name, tc := range map[string]struct {
		organization Settings
		choice       Choice
		protected    bool
		refused      []string
	}{
		"nothing chosen":           {organization: free},
		"within the limits":        {organization: free, choice: Choice{Expiry: new(7 * day), Folder: new(""), Naming: new(Original), DatePattern: new(DatePattern("YYYY-MM"))}},
		"too long":                 {organization: free, choice: Choice{Expiry: new(8 * day)}, refused: []string{"expires_in_seconds"}},
		"permanent":                {organization: free, choice: Choice{Expiry: new(Forever)}, refused: []string{"expires_in_seconds"}},
		"password missing":         {organization: locked, refused: []string{"password"}},
		"password given":           {organization: locked, protected: true},
		"public, password needed":  {organization: locked, choice: Choice{Visibility: new(Public)}, refused: []string{"visibility"}},
		"members, password needed": {organization: locked, choice: Choice{Visibility: new(Members)}},
		"protected without one":    {organization: free, choice: Choice{Visibility: new(Password)}, refused: []string{"password"}},
		"fixed and followed":       {organization: fixed, choice: Choice{Expiry: new(hour), Folder: new("shots"), Naming: new(Random)}},
		"fixed and stricter":       {organization: fixed, choice: Choice{Visibility: new(Members)}},
		"fixed and changed": {
			organization: fixed, choice: Choice{Expiry: new(2 * day), Folder: new("own"), Naming: new(Original), DatePattern: new(DatePattern("YYYY-MM"))},
			refused: []string{"expires_in_seconds", "naming", "folder", "date_pattern"},
		},
		"links are off": {organization: closed, choice: Choice{Visibility: new(Public)}, refused: []string{"visibility"}},
		"links are off, with a password": {
			organization: closed, choice: Choice{Visibility: new(Password)}, protected: true, refused: []string{"visibility"},
		},
	} {
		if _, err := Resolve(tc.organization, Settings{}).Apply(tc.choice, tc.protected); !slices.Equal(refusedFields(t, err), tc.refused) {
			t.Errorf("%s = %v, want %v", name, err, tc.refused)
		}
	}
	plan, err := Resolve(free, Settings{}).Apply(Choice{Expiry: new(hour)}, true)
	if err != nil || plan.DefaultExpiry != hour || plan.Visibility != Password || plan.Folder != "shots" {
		t.Errorf("plan = %+v, %v", plan, err)
	}
}

func TestLinksAgainstTheLimits(t *testing.T) {
	t.Parallel()
	made := time.Now().Add(-3 * 24 * time.Hour)
	in := func(l Lifetime) *time.Time { return l.From(made) }
	week, locked := Resolve(Settings{MaxExpiry: new(7 * day)}, Settings{}), Resolve(Settings{RequirePassword: new(true)}, Settings{})
	for name, tc := range map[string]struct {
		rules         Effective
		before, after Link
		refused       []string
	}{
		"nothing changes":           {week, Link{made, nil, false}, Link{made, nil, false}, nil},
		"shorter":                   {week, Link{made, nil, false}, Link{made, in(30 * day), false}, nil},
		"up to the limit":           {week, Link{made, in(4 * day), false}, Link{made, in(7 * day), false}, nil},
		"past the limit":            {week, Link{made, in(4 * day), false}, Link{made, in(8 * day), false}, []string{"expires_at"}},
		"permanent":                 {week, Link{made, in(4 * day), false}, Link{made, nil, false}, []string{"expires_at"}},
		"password removed":          {locked, Link{made, in(day), true}, Link{made, in(day), false}, []string{"password"}},
		"never had a password":      {locked, Link{made, in(day), false}, Link{made, in(hour), false}, nil},
		"password removed, no rule": {week, Link{made, in(day), true}, Link{made, in(day), false}, nil},
	} {
		if err := tc.rules.CheckChange(tc.before, tc.after); !slices.Equal(refusedFields(t, err), tc.refused) {
			t.Errorf("%s = %v, want %v", name, err, tc.refused)
		}
	}
	if got := refusedFields(t, week.CheckNew(Link{CreatedAt: made})); !slices.Equal(got, []string{"expires_at"}) {
		t.Errorf("a new permanent link = %v", got)
	}
	if got := refusedFields(t, locked.CheckNew(Link{CreatedAt: made, ExpiresAt: in(day)})); !slices.Equal(got, []string{"password"}) {
		t.Errorf("a new open link = %v", got)
	}
}

func TestChoicesAreValidated(t *testing.T) {
	t.Parallel()
	for name, choice := range map[string]Choice{
		"expires_in_seconds": {Expiry: new(Lifetime(59))}, "visibility": {Visibility: new(Visibility("link"))}, "naming": {Naming: new(Naming(""))},
		"folder": {Folder: new("a/../b")}, "date_pattern": {DatePattern: new(DatePattern("DD"))},
	} {
		var fields validate.Fields
		choice.Check(&fields)
		var p *problem.Error
		if err := fields.Err(); !errors.As(err, &p) || len(p.Fields) != 1 || p.Fields[0].Field != name {
			t.Errorf("%s = %v", name, err)
		}
	}
}

func TestDateFoldersUseUTC(t *testing.T) {
	t.Parallel()
	at := time.Date(2027, 1, 1, 1, 30, 0, 0, time.FixedZone("CET", 3600))
	for pattern, want := range map[DatePattern]string{noDate: "", "YYYY-MM": "2027-01", "YYYY/MM/DD": "2027/01/01"} {
		if got := pattern.Folder(at); got != want {
			t.Errorf("%s = %q", pattern, got)
		}
	}
	if got := DatePattern("YYYY-MM-DD").Folder(at.Add(-time.Hour)); got != "2026-12-31" {
		t.Errorf("before midnight UTC = %q", got)
	}
}
