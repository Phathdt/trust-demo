// Package repositories adapts sqlc-generated queries to the project repository port.
package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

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

func toEntity(p gen.Project) entities.Project {
	return entities.Project{ID: p.ID, Name: p.Name, Description: p.Description, CreatedAt: p.CreatedAt.Time}
}

func mapErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return exceptions.ErrNotFound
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
