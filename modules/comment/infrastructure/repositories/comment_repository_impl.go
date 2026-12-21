// Package repositories adapts sqlc-generated queries to the comment repository port.
package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"trust-demo/modules/comment/domain/entities"
	"trust-demo/modules/comment/domain/exceptions"
	"trust-demo/modules/comment/domain/interfaces"
	"trust-demo/modules/comment/infrastructure/query/gen"
)

// foreignKeyViolation is the Postgres SQLSTATE for a missing referenced row.
const foreignKeyViolation = "23503"

type commentRepository struct {
	q *gen.Queries
}

func NewCommentRepository(db gen.DBTX) interfaces.CommentRepository {
	return &commentRepository{q: gen.New(db)}
}

func toEntity(c *gen.Comment) entities.Comment {
	if c == nil {
		return entities.Comment{}
	}
	return entities.Comment{
		ID: c.ID, TaskID: c.TaskID, AuthorID: c.AuthorID.Ptr(), Body: c.Body,
		CreatedAt: c.CreatedAt.Time, UpdatedAt: c.UpdatedAt.Time,
	}
}

func mapErr(err error) error {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return exceptions.ErrNotFound
	case errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation && pgErr.ConstraintName == "comments_author_fkey":
		return exceptions.ErrAuthorNotMember
	}
	return err
}

func (r *commentRepository) Create(ctx context.Context, taskID, authorID int64, body string) (entities.Comment, error) {
	c, err := r.q.CreateComment(ctx, gen.CreateCommentParams{TaskID: taskID, AuthorID: authorID, Body: body})
	if errors.Is(err, pgx.ErrNoRows) {
		// The INSERT ... SELECT produced no row: the task does not exist.
		return entities.Comment{}, exceptions.ErrTaskNotFound
	}
	return toEntity(c), mapErr(err)
}

func (r *commentRepository) Get(ctx context.Context, id int64) (entities.Comment, error) {
	c, err := r.q.GetComment(ctx, id)
	return toEntity(c), mapErr(err)
}

func (r *commentRepository) TaskExists(ctx context.Context, taskID int64) (bool, error) {
	return r.q.TaskExists(ctx, taskID)
}

func (r *commentRepository) ListByTask(ctx context.Context, taskID int64) ([]entities.Comment, error) {
	rows, err := r.q.ListTaskComments(ctx, taskID)
	if err != nil {
		return nil, err
	}
	out := make([]entities.Comment, 0, len(rows))
	for _, c := range rows {
		out = append(out, toEntity(c))
	}
	return out, nil
}

func (r *commentRepository) UpdateBody(ctx context.Context, id int64, body string) (entities.Comment, error) {
	c, err := r.q.UpdateCommentBody(ctx, gen.UpdateCommentBodyParams{ID: id, Body: body})
	return toEntity(c), mapErr(err)
}

func (r *commentRepository) Delete(ctx context.Context, id int64) error {
	n, err := r.q.DeleteComment(ctx, id)
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return exceptions.ErrNotFound
	}
	return nil
}
