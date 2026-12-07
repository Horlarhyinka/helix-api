package repositories

import (
	"context"
	"helix-api/internal/models"
)

type OutboxOption struct{}
type ListOutboxOption struct {
	OutboxOption
	PaginateOption
}
type ListOutboxFilter struct {
	Prioritize *bool
	Status     *string
	OrderBy    string
	OrderDir   string
}

type OutboxRepository interface {
	CreateOutbox(ctx context.Context, outbox models.Outbox) (*models.Outbox, error)
	UpdateOutbox(ctx context.Context, outbox models.Outbox) (*models.Outbox, error)
	ListOutbox(ctx context.Context, filter *ListOutboxFilter, opts *ListOutboxOption) ([]*models.Outbox, *PageResponse, error)
	BatchDeleteByIds(ctx context.Context, ids []string) error
	DeleteByID(ctx context.Context, id string) error
	BatchDeleteByIdentifiers(ctx context.Context, identifiers []string) error
	DeleteByIdentifier(ctx context.Context, identifier string) error
}
