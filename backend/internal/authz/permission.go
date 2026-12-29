package authz

import (
	"slices"
	"strings"
)

type Permission string

const (
	OrgRead       Permission = "org:read"
	OrgUpdate     Permission = "org:update"
	OrgDelete     Permission = "org:delete"
	MemberRead    Permission = "member:read"
	MemberManage  Permission = "member:manage"
	RoleManage    Permission = "role:manage"
	TeamManage    Permission = "team:manage"
	APIKeyRead    Permission = "api_key:read"
	APIKeyCreate  Permission = "api_key:create"
	APIKeyRevoke  Permission = "api_key:revoke"
	AuditRead     Permission = "audit:read"
	ProjectCreate Permission = "project:create"
	ProjectRead   Permission = "project:read"
	ProjectUpdate Permission = "project:update"
	ProjectDelete Permission = "project:delete"
	ProjectGrant  Permission = "project:grant"
	BucketCreate  Permission = "bucket:create"
	BucketRead    Permission = "bucket:read"
	BucketUpdate  Permission = "bucket:update"
	BucketDelete  Permission = "bucket:delete"
	ObjectRead    Permission = "object:read"
	ObjectWrite   Permission = "object:write"
	ObjectDelete  Permission = "object:delete"

	SharesCreate         Permission = "shares.create"
	SharesReadOwn        Permission = "shares.read.own"
	SharesReadAll        Permission = "shares.read.all"
	SharesUpdateOwn      Permission = "shares.update.own"
	SharesUpdateAll      Permission = "shares.update.all"
	SharesRevokeOwn      Permission = "shares.revoke.own"
	SharesRevokeAll      Permission = "shares.revoke.all"
	SharesSettingsManage Permission = "shares.settings.manage"

	OrgSecurityManage    Permission = "org.security.manage"
	ServiceAccountManage Permission = "service_account:manage"

	ObjectList Permission = "object:list"

	QuotaManage Permission = "quota:manage"
)

var All = Set{
	OrgRead, OrgUpdate, OrgDelete, MemberRead, MemberManage, RoleManage, TeamManage, ServiceAccountManage,
	APIKeyRead, APIKeyCreate, APIKeyRevoke, AuditRead,
	ProjectCreate, ProjectRead, ProjectUpdate, ProjectDelete, ProjectGrant,
	BucketCreate, BucketRead, BucketUpdate, BucketDelete,
	ObjectRead, ObjectWrite, ObjectDelete,
	SharesCreate, SharesReadOwn, SharesReadAll, SharesUpdateOwn, SharesUpdateAll, SharesRevokeOwn, SharesRevokeAll, SharesSettingsManage,
	OrgSecurityManage, QuotaManage,
}

var OwnerOnly = Set{OrgDelete, OrgSecurityManage}

var administration = Set{MemberManage, RoleManage, TeamManage, ProjectGrant}

var Scopes = ServiceAccountScopes.Without(administration)

var ServiceAccountScopes = All.Without(Set{OrgDelete, OrgSecurityManage, ServiceAccountManage, APIKeyCreate, APIKeyRevoke, SharesSettingsManage, QuotaManage})

var InProject = Set{
	ProjectRead, ProjectUpdate, ProjectDelete, ProjectGrant,
	BucketCreate, BucketRead, BucketUpdate, BucketDelete,
	ObjectRead, ObjectWrite, ObjectDelete,
	SharesCreate, SharesReadOwn, SharesReadAll, SharesUpdateOwn, SharesUpdateAll, SharesRevokeOwn, SharesRevokeAll, SharesSettingsManage,
}

var BucketScopes = Set{BucketRead, ObjectRead, ObjectWrite, ObjectDelete, SharesCreate}

var S3Scopes = Set{BucketRead, ObjectRead, ObjectWrite, ObjectDelete}

var ServiceAccountS3Scopes = Set{ObjectList, ObjectRead, ObjectWrite, ObjectDelete}

type Set []Permission

func (s Set) Has(p Permission) bool {
	return slices.Contains(s, p)
}

func (s Set) Covers(other Set) bool {
	return !slices.ContainsFunc(other, func(p Permission) bool { return !s.Has(p) })
}

func (s Set) Intersect(other Set) Set {
	out := Set{}
	for _, p := range s {
		if other.Has(p) {
			out = append(out, p)
		}
	}
	return out
}

func (s Set) Without(other Set) Set {
	out := Set{}
	for _, p := range s {
		if !other.Has(p) {
			out = append(out, p)
		}
	}
	return out
}

func (s Set) WithListing() Set {
	if s.Has(ObjectRead) {
		return s.Union(Set{ObjectList})
	}
	return s
}

func (s Set) Union(other Set) Set {
	return append(s.Without(nil), other.Without(s)...)
}

const (
	RoleOwner         = "owner"
	RoleAdmin         = "admin"
	RoleDeveloper     = "developer"
	RoleViewer        = "viewer"
	RoleProjectMember = "project-member"
)

type builtInRole struct {
	key, name   string
	permissions Set
}

var builtInRoles = []builtInRole{
	{RoleOwner, "Owner", All},
	{RoleAdmin, "Admin", All.Without(OwnerOnly)},
	{RoleDeveloper, "Developer", Set{
		OrgRead, MemberRead, APIKeyRead, APIKeyCreate,
		ProjectCreate, ProjectRead, ProjectUpdate,
		BucketCreate, BucketRead, BucketUpdate,
		ObjectRead, ObjectWrite, ObjectDelete,
		SharesCreate, SharesReadOwn, SharesUpdateOwn, SharesRevokeOwn,
	}},
	{RoleViewer, "Viewer", Set{OrgRead, MemberRead, ProjectRead, BucketRead, ObjectRead}},
	{RoleProjectMember, "Project Member", Set{OrgRead}},
}

func IsBuiltInRoleName(name string) bool {
	return slices.ContainsFunc(builtInRoles, func(r builtInRole) bool { return strings.EqualFold(r.name, name) })
}
