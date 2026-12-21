// Package interfaces declares the ports between layers.
package interfaces

import (
	"context"

	"trust-demo/modules/project/application/dto"
)

// ProjectService is consumed by the HTTP handlers (cmd/handlers).
type ProjectService interface {
	Create(ctx context.Context, in dto.CreateProjectRequest) (dto.ProjectResponse, error)
	Get(ctx context.Context, id int64) (dto.ProjectResponse, error)
	List(ctx context.Context) ([]dto.ProjectResponse, error)
	Update(ctx context.Context, id int64, in dto.UpdateProjectRequest) (dto.ProjectResponse, error)
	Delete(ctx context.Context, id int64) error

	AddMember(ctx context.Context, projectID int64, in dto.AddMemberRequest) (dto.MemberResponse, error)
	RemoveMember(ctx context.Context, projectID, userID int64) error
	ListMembers(ctx context.Context, projectID int64) ([]dto.MemberResponse, error)
}
