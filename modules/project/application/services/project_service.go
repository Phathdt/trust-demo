// Package services implements project use cases on top of the repository port.
package services

import (
	"context"

	"trust-demo/modules/project/application/dto"
	"trust-demo/modules/project/domain/entities"
	"trust-demo/modules/project/domain/interfaces"
)

type projectService struct {
	repo interfaces.ProjectRepository
	uow  interfaces.UnitOfWork
}

// NewProjectService reads through repo directly; writes that span tables go through uow.
func NewProjectService(repo interfaces.ProjectRepository, uow interfaces.UnitOfWork) interfaces.ProjectService {
	return &projectService{repo: repo, uow: uow}
}

func (s *projectService) Create(ctx context.Context, in dto.CreateProjectRequest) (dto.ProjectResponse, error) {
	name, err := entities.NormalizeName(in.Name)
	if err != nil {
		return dto.ProjectResponse{}, err
	}
	if err := entities.ValidateDescription(in.Description); err != nil {
		return dto.ProjectResponse{}, err
	}
	memberIDs, err := uniqueUserIDs(in.MemberIDs)
	if err != nil {
		return dto.ProjectResponse{}, err
	}
	// The project and its initial members are one transaction: if any user does not exist the
	// project is not created either.
	var (
		p       entities.Project
		members []entities.Member
	)
	err = s.uow.Do(ctx, func(ctx context.Context, repo interfaces.ProjectRepository) error {
		members = members[:0]
		created, err := repo.Create(ctx, name, in.Description)
		if err != nil {
			return err
		}
		p = created
		for _, uid := range memberIDs {
			m, err := repo.AddMember(ctx, p.ID, uid)
			if err != nil {
				return err
			}
			members = append(members, m)
		}
		return nil
	})
	if err != nil {
		return dto.ProjectResponse{}, err
	}
	out := dto.FromEntity(p)
	for _, m := range members {
		out.Members = append(out.Members, dto.MemberFromEntity(m))
	}
	return out, nil
}

// uniqueUserIDs rejects invalid ids and drops repeats, keeping the first occurrence order.
func uniqueUserIDs(ids []int64) ([]int64, error) {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if err := entities.ValidateUserID(id); err != nil {
			return nil, err
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out, nil
}

func (s *projectService) Get(ctx context.Context, id int64) (dto.ProjectResponse, error) {
	p, err := s.repo.Get(ctx, id)
	if err != nil {
		return dto.ProjectResponse{}, err
	}
	return dto.FromEntity(p), nil
}

func (s *projectService) List(ctx context.Context) ([]dto.ProjectResponse, error) {
	ps, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ProjectResponse, 0, len(ps))
	for _, p := range ps {
		out = append(out, dto.FromEntity(p))
	}
	return out, nil
}

func (s *projectService) Update(ctx context.Context, id int64, in dto.UpdateProjectRequest) (dto.ProjectResponse, error) {
	name, err := entities.NormalizeName(in.Name)
	if err != nil {
		return dto.ProjectResponse{}, err
	}
	if err := entities.ValidateDescription(in.Description); err != nil {
		return dto.ProjectResponse{}, err
	}
	p, err := s.repo.Update(ctx, id, name, in.Description)
	if err != nil {
		return dto.ProjectResponse{}, err
	}
	return dto.FromEntity(p), nil
}

func (s *projectService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *projectService) AddMember(ctx context.Context, projectID int64, in dto.AddMemberRequest) (dto.MemberResponse, error) {
	if err := entities.ValidateUserID(in.UserID); err != nil {
		return dto.MemberResponse{}, err
	}
	m, err := s.repo.AddMember(ctx, projectID, in.UserID)
	if err != nil {
		return dto.MemberResponse{}, err
	}
	return dto.MemberFromEntity(m), nil
}

func (s *projectService) RemoveMember(ctx context.Context, projectID, userID int64) error {
	return s.repo.RemoveMember(ctx, projectID, userID)
}

// ListMembers fails with ErrNotFound for an unknown project instead of returning an empty list.
func (s *projectService) ListMembers(ctx context.Context, projectID int64) ([]dto.MemberResponse, error) {
	if _, err := s.repo.Get(ctx, projectID); err != nil {
		return nil, err
	}
	ms, err := s.repo.ListMembers(ctx, projectID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.MemberResponse, 0, len(ms))
	for _, m := range ms {
		out = append(out, dto.MemberFromEntity(m))
	}
	return out, nil
}
