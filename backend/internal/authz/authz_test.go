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
	for _, p := range []Permission{OrgDelete, MemberManage, APIKeyCreate, APIKeyRevoke, SharesSettingsManage} {
		if Scopes.Has(p) {
			t.Errorf("an API key can carry %s", p)
		}
	}
}

func TestOnlyAdministratorsReachLinksOfOthers(t *testing.T) {
	wide := Set{SharesReadAll, SharesUpdateAll, SharesRevokeAll, SharesSettingsManage}
	own := Set{SharesCreate, SharesReadOwn, SharesUpdateOwn, SharesRevokeOwn}
	for _, role := range builtInRoles {
		switch held := role.permissions; role.key {
		case RoleOwner, RoleAdmin:
			if !held.Covers(wide) || !held.Covers(own) {
				t.Errorf("%s lacks sharing permissions: %v", role.key, held)
			}
		case RoleDeveloper:
			if !held.Covers(own) || len(held.Intersect(wide)) != 0 {
				t.Errorf("%s = %v", role.key, held)
			}
		default:
			if len(held.Intersect(append(wide, own...))) != 0 {
				t.Errorf("%s can share: %v", role.key, held)
			}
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
