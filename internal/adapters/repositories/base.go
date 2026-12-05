package repositories

import (
	"context"

	"gorm.io/gorm"

	repoInterface "helix-api/internal/interfaces/repositories"
)

type BaseRepo struct {
	db *gorm.DB
}

const TransactionCtxKey = "tx"

func NewBaseRepo(db *gorm.DB) repoInterface.BaseRepository {
	return &BaseRepo{
		db: db,
	}

}

func (r *BaseRepo) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		ctx = context.WithValue(ctx, TransactionCtxKey, tx)
		err := fn(ctx)
		ctx = context.WithValue(ctx, TransactionCtxKey, nil)
		return err
	})
}

func (r *BaseRepo) TxOpen(ctx context.Context) bool {
	db := ctx.Value(TransactionCtxKey).(*gorm.DB)
	return db != nil
}

func (r *BaseRepo) GetDb(ctx context.Context) *gorm.DB {
	db := ctx.Value(TransactionCtxKey)
	if db == nil {
		return r.db
	}
	if _, ok := db.(*gorm.DB); !ok {
		return r.db
	}
	return r.db
}
