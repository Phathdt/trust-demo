// Package dto contains the request and response shapes used across the API boundary.
package dto

import (
	"time"

	"trust-demo/modules/project/domain/entities"
)

type CreateProjectRequest struct {
	Name        string `json:"name" validate:"required,max=100"`
	Description string `json:"description" validate:"max=2000"`
	// MemberIDs are added together with the project, in the same transaction.
	MemberIDs []int64 `json:"member_ids" validate:"omitempty,max=100,dive,gt=0"`
}

type UpdateProjectRequest struct {
	Name        string `json:"name" validate:"required,max=100"`
	Description string `json:"description" validate:"max=2000"`
}

type ProjectResponse struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	// Members is only filled by create, where the initial members are part of the request.
	Members []MemberResponse `json:"members,omitempty"`
}

type AddMemberRequest struct {
	UserID int64 `json:"user_id" validate:"gt=0"`
}

type MemberResponse struct {
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
}

func MemberFromEntity(m entities.Member) MemberResponse {
	return MemberResponse{UserID: m.UserID, Name: m.Name, Email: m.Email}
}

func FromEntity(p entities.Project) ProjectResponse {
	return ProjectResponse{ID: p.ID, Name: p.Name, Description: p.Description, CreatedAt: p.CreatedAt}
}
