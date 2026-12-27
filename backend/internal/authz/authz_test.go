package authz

import "testing"

func TestBuiltInRolesNest(t *testing.T) {
	for i := 1; i < len(builtInRoles); i++ {
		higher, lower := builtInRoles[i-1], builtInRoles[i]
		if !higher.permissions.Covers(lower.permissions) {
			t.Errorf("%s does not cover %s", higher.key, lower.key)
		}
		if lower.permissions.Covers(higher.permissions) {
			t.Errorf("%s is not weaker than %s", lower.key, higher.key)
		}
	}
}

func TestScopesExcludeAccountTakeoverPermissions(t *testing.T) {
	for _, p := range []Permission{OrgDelete, MemberManage, APIKeyCreate, APIKeyRevoke} {
		if Scopes.Has(p) {
			t.Errorf("an API key can carry %s", p)
		}
	}
}

func TestSetOperations(t *testing.T) {
	a, b := Set{OrgRead, ObjectRead}, Set{ObjectRead, ObjectWrite}
	if got := a.Intersect(b); len(got) != 1 || got[0] != ObjectRead {
		t.Errorf("intersect = %v", got)
	}
	if a.Covers(b) || !a.Covers(Set{OrgRead}) || !a.Covers(nil) {
		t.Error("covers is wrong")
	}
}
