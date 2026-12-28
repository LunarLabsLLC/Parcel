package tenancy

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

type Project struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	Slug           string    `json:"slug"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	Permissions    authz.Set `json:"permissions"`
}

const projectColumns = `id::text, organization_id::text, slug, name, description, created_at, updated_at`

func (s *Service) ListProjects(ctx context.Context, grant authz.Grant, page paging.Page) (paging.List[Project], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[Project]{}, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+projectColumns+`, coalesce(a.permissions, '{}') FROM projects
		LEFT JOIN (
			SELECT project_id, array_agg(DISTINCT permission) AS permissions FROM project_permissions, unnest(permissions) permission
			WHERE organization_id = $1 AND actor_id = $5 GROUP BY project_id
		) a ON a.project_id = id
		WHERE organization_id = $1 AND ($2::timestamptz IS NULL OR (created_at, id) < ($2, $3::uuid)) AND ($6 OR $7 = ANY (a.permissions))
		ORDER BY created_at DESC, id DESC
		LIMIT $4`, grant.OrgID, at, id, page.Limit+1, grant.ActorID(), grant.Permissions.Has(authz.ProjectRead), authz.ProjectRead)
	if err != nil {
		return paging.List[Project]{}, fmt.Errorf("list projects: %w", err)
	}
	projects, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Project])
	if err != nil {
		return paging.List[Project]{}, fmt.Errorf("read projects: %w", err)
	}
	for i := range projects {
		projects[i].Permissions = grant.WithAccess(projects[i].Permissions)
	}
	return paging.Cut(projects, page.Limit, func(p Project) paging.TimeCursor {
		return paging.TimeCursor{At: p.CreatedAt, ID: p.ID}
	}), nil
}

func (s *Service) CreateProject(ctx context.Context, grant authz.Grant, name, slug, description string) (Project, error) {
	var fields validate.Fields
	name = fields.Name("name", name)
	slug = fields.Slug("slug", slug, 2, 48)
	description = fields.Description("description", description)
	if err := fields.Err(); err != nil {
		return Project{}, err
	}
	var project Project
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		project, err = oneProject(tx.Query(ctx, `
			INSERT INTO projects (organization_id, slug, name, description, created_by) VALUES ($1, $2, $3, $4, nullif($5, '')::uuid)
			RETURNING `+projectColumns+`, $6::text[]`, grant.OrgID, slug, name, description, grant.UserID, grant.Permissions))
		if err != nil {
			return err
		}
		return recordProject(ctx, tx, "project.create", project)
	})
	if _, taken := database.UniqueViolation(err); taken {
		return Project{}, slugTaken()
	}
	return project, err
}

func (s *Service) GetProject(ctx context.Context, grant authz.Grant) (Project, error) {
	return oneProject(s.pool.Query(ctx, `SELECT `+projectColumns+`, $3::text[] FROM projects WHERE organization_id = $1 AND id = $2`,
		grant.OrgID, grant.ProjectID, grant.Permissions))
}

func (s *Service) UpdateProject(ctx context.Context, grant authz.Grant, name, description *string) (Project, error) {
	var fields validate.Fields
	if name == nil && description == nil {
		fields.Add("body", "must change at least one field")
	}
	if name != nil {
		*name = fields.Name("name", *name)
	}
	if description != nil {
		*description = fields.Description("description", *description)
	}
	if err := fields.Err(); err != nil {
		return Project{}, err
	}
	var project Project
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		project, err = oneProject(tx.Query(ctx, `
			UPDATE projects SET name = coalesce($3, name), description = coalesce($4, description), updated_at = now()
			WHERE organization_id = $1 AND id = $2 RETURNING `+projectColumns+`, $5::text[]`,
			grant.OrgID, grant.ProjectID, name, description, grant.Permissions))
		if err != nil {
			return err
		}
		return recordProject(ctx, tx, "project.update", project)
	})
	return project, err
}

func (s *Service) DeleteProject(ctx context.Context, grant authz.Grant) error {
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		project, err := oneProject(tx.Query(ctx, `
			DELETE FROM projects WHERE organization_id = $1 AND id = $2 RETURNING `+projectColumns+`, $3::text[]`,
			grant.OrgID, grant.ProjectID, grant.Permissions))
		if err != nil {
			return err
		}
		return recordProject(ctx, tx, "project.delete", project)
	})
	if _, used := database.ForeignKeyViolation(err); used {
		return problem.Conflict("project_not_empty", "Delete the buckets in this project first.")
	}
	return err
}

func oneProject(rows pgx.Rows, err error) (Project, error) {
	if err != nil {
		return Project{}, fmt.Errorf("query project: %w", err)
	}
	project, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Project])
	if errors.Is(err, pgx.ErrNoRows) {
		return Project{}, problem.NotFound("project")
	}
	return project, err
}

func recordProject(ctx context.Context, tx pgx.Tx, action string, project Project) error {
	return audit.Record(ctx, tx, audit.Entry{
		Action:    action,
		OrgID:     project.OrganizationID,
		ProjectID: project.ID,
		Resource:  audit.Resource{Type: "project", ID: &project.ID, Name: project.Name},
	})
}
