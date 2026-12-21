package interfaces

import (
	"context"

	"trust-demo/modules/project/domain/entities"
)

// ProjectRepository is implemented by the infrastructure layer.
type ProjectRepository interface {
	Create(ctx context.Context, name, description string) (entities.Project, error)
	Get(ctx context.Context, id int64) (entities.Project, error)
	List(ctx context.Context) ([]entities.Project, error)
	Update(ctx context.Context, id int64, name, description string) (entities.Project, error)
	Delete(ctx context.Context, id int64) error

	// AddMember is idempotent: adding an existing member returns it unchanged.
	AddMember(ctx context.Context, projectID, userID int64) (entities.Member, error)
	RemoveMember(ctx context.Context, projectID, userID int64) error
	ListMembers(ctx context.Context, projectID int64) ([]entities.Member, error)
}

// UnitOfWork runs fn in one transaction: it commits when fn returns nil and rolls back on any
// error, so everything fn wrote through repo (projects and memberships) succeeds or fails together.
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context, repo ProjectRepository) error) error
}
