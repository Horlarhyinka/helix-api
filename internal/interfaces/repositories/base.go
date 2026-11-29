package repositories

import (
	"context"

	"gorm.io/gorm"
)

// type Tx interface{}

type RepoUpdateMap map[string]any
type PaginateOption struct {
	Cursor   *string
	Limit    int32
	OrderBy  *string
	OrderDir *string
}
type PageResponse struct {
	Cursor   string
	Total    int
	Metadata string
}

type BaseRepository interface {
	// run db operations in transaction
	WithTx(ctx context.Context, fn func(tx context.Context) error) error
	GetDb(ctx context.Context) *gorm.DB
	TxOpen(ctx context.Context) bool
}

const (
	OrderDirectionAsc  = "asc"
	OrderDirectionDesc = "desc"
)

var orderDirectionOpts = map[string]struct{}{
	OrderDirectionAsc:  {},
	OrderDirectionDesc: {},
}
