package repositories

import (
	"context"
	"uuid"

	"helix-api/internal/models"
)

type ListMembersFilter struct{}
type MemberOption struct{}
type ListMembersOpt struct {
	PaginateOption
	MemberOption
}

type MemberRequestOption struct{}
type ListMembersRequestsFilter struct{}
type ListMembersRequestsOpt struct {
	PaginateOption
	MemberRequestOption
}

type Member interface {
	BaseRepository
	CreateMember(ctx context.Context, member models.ProjectMember) (*models.ProjectMember, error)
	CreateMemberRequest(ctx context.Context, request models.ProjectMemberRequest) (*models.ProjectMemberRequest, error)
	ListMembers(ctx context.Context, filter *ListMembersFilter, opts *ListMembersOpt) ([]*models.ProjectMember, error)
	ListMemberRequests(ctx context.Context, filter *ListMembersRequestsFilter, opts *ListMembersRequestsOpt) ([]*models.ProjectMemberRequest, error)
	UpdateMember(ctx context.Context, data RepoUpdateMap) (*models.ProjectMember, error)
	UpdateMemberRequest(ctx context.Context, data RepoUpdateMap) (*models.ProjectMemberRequest, error)
	GetMemberById(ctx context.Context, id uuid.UUID, opts *MemberOption) (*models.ProjectMember, error)
	GetMemberByUserId(ctx context.Context, id uuid.UUID, opts *MemberOption) (*models.ProjectMember, error)
	GetMemberRequestById(ctx context.Context, id uuid.UUID, opts *MemberRequestOption) (*models.ProjectMemberRequest, error)
	DeleteMember(ctx context.Context, id uuid.UUID) (*models.ProjectMember, error)
	DeleteMemberRequest(ctx context.Context, id uuid.UUID) (*models.ProjectMemberRequest, error)
}
