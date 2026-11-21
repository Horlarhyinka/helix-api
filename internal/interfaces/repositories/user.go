package repositories

import (
	"context"
	"uuid"

	"github.com/Horlarhyinka/helix-api/internal/models"
)

type ListUserFilter struct{}
type ListUserOptions struct{}

type UserRepository interface {
	CreateUser(ctx context.Context, user models.User) (*models.User, error)
	ListUsers(ctx context.Context, filter *ListUserFilter, opts *ListUserOptions) ([]*models.User, error)
	GetUser(ctx context.Context) (*models.User, error)
	Update(ctx context.Context, data map[string]any) (*models.User, error)
	Delete(ctx context.Context, userID uuid.UUID) (error)
}