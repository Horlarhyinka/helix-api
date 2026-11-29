package cache

import "context"

type CacheClient interface {
	Set(ctx context.Context, key string, data any, ttl_sec *int64) error
	Get(ctx context.Context, key string) ([]byte, error)
	Del(ctx context.Context, key string) error
	DelMatch(ctx context.Context, patterns []string) error
}
