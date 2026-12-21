package interfaces

import (
	"context"

	"trust-demo/modules/user/domain/entities"
)

// UserRepository is implemented by the infrastructure layer.
type UserRepository interface {
	Create(ctx context.Context, name, email string) (entities.User, error)
	Get(ctx context.Context, id int64) (entities.User, error)
	List(ctx context.Context) ([]entities.User, error)
	Update(ctx context.Context, id int64, name, email string) (entities.User, error)
	Delete(ctx context.Context, id int64) error
}
