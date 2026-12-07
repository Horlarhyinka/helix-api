package utils

import (
	"context"
	"crypto/rand"
	"math/big"
	"time"
)

func Jitter(ctx context.Context, min, max time.Duration) error {
	if max <= min {
		return nil
	}

	diff := max - min
	n, err := rand.Int(rand.Reader, big.NewInt(int64(diff)))
	if err != nil {
		return err
	}

	delay := min + time.Duration(n.Int64())

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
