package repositories

import (
	"context"

)

type Tx interface {}

type BaseRepository interface {
	// run db operations in transaction
	WithTx(ctx context.Context, fn func (tx Tx) error) error
}
