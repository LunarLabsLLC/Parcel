package authz

import "slices"

type Permission string

const (
	OrgRead       Permission = "org:read"
	OrgUpdate     Permission = "org:update"
	OrgDelete     Permission = "org:delete"
	MemberRead    Permission = "member:read"
	MemberManage  Permission = "member:manage"
	APIKeyRead    Permission = "api_key:read"
	APIKeyCreate  Permission = "api_key:create"
	APIKeyRevoke  Permission = "api_key:revoke"
	AuditRead     Permission = "audit:read"
	ProjectCreate Permission = "project:create"
	ProjectRead   Permission = "project:read"
	ProjectUpdate Permission = "project:update"
	ProjectDelete Permission = "project:delete"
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

	OrgSecurityManage Permission = "org.security.manage"
)

var All = Set{
	OrgRead, OrgUpdate, OrgDelete, MemberRead, MemberManage, APIKeyRead, APIKeyCreate, APIKeyRevoke, AuditRead,
	ProjectCreate, ProjectRead, ProjectUpdate, ProjectDelete,
	BucketCreate, BucketRead, BucketUpdate, BucketDelete,
	ObjectRead, ObjectWrite, ObjectDelete,
	SharesCreate, SharesReadOwn, SharesReadAll, SharesUpdateOwn, SharesUpdateAll, SharesRevokeOwn, SharesRevokeAll, SharesSettingsManage,
	OrgSecurityManage,
}

var sessionOnly = Set{OrgDelete, MemberManage, APIKeyCreate, APIKeyRevoke, SharesSettingsManage, OrgSecurityManage}

var Scopes = All.Without(sessionOnly)

var BucketScopes = Set{BucketRead, ObjectRead, ObjectWrite, ObjectDelete, SharesCreate}

var S3Scopes = Set{BucketRead, ObjectRead, ObjectWrite, ObjectDelete}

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

const (
	RoleOwner     = "owner"
	RoleAdmin     = "admin"
	RoleDeveloper = "developer"
	RoleViewer    = "viewer"
)

type builtInRole struct {
	key, name   string
	permissions Set
}

var builtInRoles = []builtInRole{
	{RoleOwner, "Owner", All},
	{RoleAdmin, "Admin", All.Without(Set{OrgDelete, OrgSecurityManage})},
	{RoleDeveloper, "Developer", Set{
		OrgRead, MemberRead, APIKeyRead, APIKeyCreate,
		ProjectCreate, ProjectRead, ProjectUpdate,
		BucketCreate, BucketRead, BucketUpdate,
		ObjectRead, ObjectWrite, ObjectDelete,
		SharesCreate, SharesReadOwn, SharesUpdateOwn, SharesRevokeOwn,
	}},
	{RoleViewer, "Viewer", Set{OrgRead, MemberRead, ProjectRead, BucketRead, ObjectRead}},
}
