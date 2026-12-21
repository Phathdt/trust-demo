// Package repositories adapts sqlc-generated queries to the project repository port.
package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"trust-demo/modules/project/domain/entities"
	"trust-demo/modules/project/domain/exceptions"
	"trust-demo/modules/project/domain/interfaces"
	"trust-demo/modules/project/infrastructure/query/gen"
)

type projectRepository struct {
	q *gen.Queries
}

func NewProjectRepository(db gen.DBTX) interfaces.ProjectRepository {
	return &projectRepository{q: gen.New(db)}
}

func toEntity(p *gen.Project) entities.Project {
	if p == nil {
		return entities.Project{}
	}
	return entities.Project{ID: p.ID, Name: p.Name, Description: p.Description, CreatedAt: p.CreatedAt.Time}
}

// foreignKeyViolation is the Postgres SQLSTATE for a missing or still-referenced row.
const foreignKeyViolation = "23503"

// mapErr translates driver errors; foreign-key failures are told apart by constraint name.
func mapErr(err error) error {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return exceptions.ErrNotFound
	case errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation:
		switch pgErr.ConstraintName {
		case "project_members_project_id_fkey":
			return exceptions.ErrNotFound
		case "project_members_user_id_fkey":
			return exceptions.ErrUserNotFound
		case "tasks_assignee_fkey":
			return exceptions.ErrMemberHasTasks
		}
	}
	return err
}

func (r *projectRepository) Create(ctx context.Context, name, description string) (entities.Project, error) {
	p, err := r.q.CreateProject(ctx, gen.CreateProjectParams{Name: name, Description: description})
	return toEntity(p), mapErr(err)
}

func (r *projectRepository) Get(ctx context.Context, id int64) (entities.Project, error) {
	p, err := r.q.GetProject(ctx, id)
	return toEntity(p), mapErr(err)
}

func (r *projectRepository) List(ctx context.Context) ([]entities.Project, error) {
	rows, err := r.q.ListProjects(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]entities.Project, 0, len(rows))
	for _, p := range rows {
		out = append(out, toEntity(p))
	}
	return out, nil
}

func (r *projectRepository) Update(ctx context.Context, id int64, name, description string) (entities.Project, error) {
	p, err := r.q.UpdateProject(ctx, gen.UpdateProjectParams{ID: id, Name: name, Description: description})
	return toEntity(p), mapErr(err)
}

func (r *projectRepository) Delete(ctx context.Context, id int64) error {
	n, err := r.q.DeleteProject(ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return exceptions.ErrNotFound
	}
	return nil
}

func (r *projectRepository) AddMember(ctx context.Context, projectID, userID int64) (entities.Member, error) {
	if err := r.q.AddProjectMember(ctx, gen.AddProjectMemberParams{ProjectID: projectID, UserID: userID}); err != nil {
		return entities.Member{}, mapErr(err)
	}
	m, err := r.q.GetProjectMember(ctx, gen.GetProjectMemberParams{ProjectID: projectID, UserID: userID})
	return entities.Member(*m), mapErr(err)
}

func (r *projectRepository) RemoveMember(ctx context.Context, projectID, userID int64) error {
	n, err := r.q.RemoveProjectMember(ctx, gen.RemoveProjectMemberParams{ProjectID: projectID, UserID: userID})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return exceptions.ErrMemberNotFound
	}
	return nil
}

func (r *projectRepository) ListMembers(ctx context.Context, projectID int64) ([]entities.Member, error) {
	rows, err := r.q.ListProjectMembers(ctx, projectID)
	if err != nil {
		return nil, err
	}
	out := make([]entities.Member, 0, len(rows))
	for _, m := range rows {
		out = append(out, entities.Member(*m))
	}
	return out, nil
}
