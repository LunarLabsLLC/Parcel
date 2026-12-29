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
	for _, p := range []Permission{OrgDelete, OrgSecurityManage, ServiceAccountManage, APIKeyCreate, APIKeyRevoke, SharesSettingsManage, QuotaManage} {
		if Scopes.Has(p) || ServiceAccountScopes.Has(p) {
			t.Errorf("an API key can carry %s", p)
		}
	}
	for _, p := range []Permission{MemberManage, RoleManage, TeamManage, ProjectGrant} {
		if Scopes.Has(p) || !ServiceAccountScopes.Has(p) {
			t.Errorf("%s: a key of a person can carry it: %v, one of a service account: %v", p, Scopes.Has(p), ServiceAccountScopes.Has(p))
		}
	}
}

func TestProjectAccessOnlyAddsWhatCountsInAProject(t *testing.T) {
	member := Grant{orgRole: Set{OrgRead, AuditRead}}
	if got := member.WithAccess(All); !got.Covers(InProject) || !got.Covers(member.orgRole) || len(got) != len(InProject)+2 {
		t.Errorf("access to a project gives %v", got.Without(InProject))
	}
	if got := member.WithAccess(nil); len(got) != 2 {
		t.Errorf("no access gives %v", got)
	}
	member.keyLimit = Set{OrgRead, ObjectRead, MemberManage}
	if got := member.WithAccess(All); len(got) != 2 || !got.Covers(Set{OrgRead, ObjectRead}) {
		t.Errorf("a key gets %v", got)
	}
	member.keyLimit = Set{}
	if got := member.WithAccess(All); len(got) != 0 {
		t.Errorf("a key without scopes gets %v", got)
	}
}

func TestAccessToOneProjectDoesNotReachTheOthers(t *testing.T) {
	member := Grant{UserID: "person", orgRole: Set{OrgRead, MemberRead}}
	if only := member.with(All).OnlyProjectsOf(); only == nil || *only != "person" {
		t.Errorf("someone with one project reaches all, not only those of %v", only)
	}
	member.orgRole = Set{ProjectRead}
	if only := member.with(nil).OnlyProjectsOf(); only != nil {
		t.Errorf("a role for all projects reaches only those of %s", *only)
	}
}

func TestAKeyIsLimitedByItsKind(t *testing.T) {
	everything := APIKeyPrincipal{Scopes: All}
	if got := everything.limit(Principal{UserID: "person"}); !got.Covers(Scopes) || len(got) != len(Scopes) {
		t.Errorf("a key of a person keeps %v", got.Without(Scopes))
	}
	if got := everything.limit(Principal{ServiceAccountID: "robot"}); !got.Covers(ServiceAccountScopes) || len(got) != len(ServiceAccountScopes) {
		t.Errorf("a key of a service account keeps %v", got.Without(ServiceAccountScopes))
	}
	everything.S3, everything.Scopes = true, append(All.Without(nil), ObjectList)
	if got := everything.limit(Principal{ServiceAccountID: "robot"}); !got.Covers(ServiceAccountS3Scopes) || len(got) != len(ServiceAccountS3Scopes) {
		t.Errorf("an S3 access key of a service account keeps %v", got)
	}
	if got := everything.limit(Principal{UserID: "person"}); !got.Covers(S3Scopes) || len(got.Without(S3Scopes).Without(Set{ObjectList})) != 0 {
		t.Errorf("an S3 access key of a person keeps %v", got)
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
