// Package services implements comment use cases on top of the repository port.
package services

import (
	"context"

	"trust-demo/modules/comment/application/dto"
	"trust-demo/modules/comment/domain/entities"
	"trust-demo/modules/comment/domain/exceptions"
	"trust-demo/modules/comment/domain/interfaces"
)

type commentService struct {
	repo interfaces.CommentRepository
}

func NewCommentService(repo interfaces.CommentRepository) interfaces.CommentService {
	return &commentService{repo: repo}
}

func (s *commentService) Create(ctx context.Context, taskID int64, in dto.CreateCommentRequest) (dto.CommentResponse, error) {
	if err := entities.ValidateAuthorID(in.AuthorID); err != nil {
		return dto.CommentResponse{}, err
	}
	body, err := entities.NormalizeBody(in.Body)
	if err != nil {
		return dto.CommentResponse{}, err
	}
	c, err := s.repo.Create(ctx, taskID, in.AuthorID, body)
	if err != nil {
		return dto.CommentResponse{}, err
	}
	return dto.FromEntity(c), nil
}

func (s *commentService) Get(ctx context.Context, id int64) (dto.CommentResponse, error) {
	c, err := s.repo.Get(ctx, id)
	if err != nil {
		return dto.CommentResponse{}, err
	}
	return dto.FromEntity(c), nil
}

// ListByTask fails with ErrTaskNotFound for an unknown task instead of returning an empty list.
func (s *commentService) ListByTask(ctx context.Context, taskID int64) ([]dto.CommentResponse, error) {
	ok, err := s.repo.TaskExists(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, exceptions.ErrTaskNotFound
	}
	cs, err := s.repo.ListByTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.CommentResponse, 0, len(cs))
	for _, c := range cs {
		out = append(out, dto.FromEntity(c))
	}
	return out, nil
}

func (s *commentService) Update(ctx context.Context, id int64, in dto.UpdateCommentRequest) (dto.CommentResponse, error) {
	body, err := entities.NormalizeBody(in.Body)
	if err != nil {
		return dto.CommentResponse{}, err
	}
	c, err := s.repo.UpdateBody(ctx, id, body)
	if err != nil {
		return dto.CommentResponse{}, err
	}
	return dto.FromEntity(c), nil
}

func (s *commentService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
