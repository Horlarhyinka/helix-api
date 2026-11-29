package cache

import (
	"context"
	"encoding/json"
	"errors"
	"helix-api/internal/config"
	"path/filepath"
	"sync"
	"time"

	iCache "helix-api/internal/interfaces/cache"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type CacheClient struct {
	client        *redis.Client
	keyStore      map[string]int64 // stores key to exp time map
	keyStoreMu    sync.Mutex
	defaultTTLSec int64
	log           *logrus.Entry
}

func NewCacheClient(cfg config.CacheConfig) iCache.CacheClient {
	cl := redis.NewClient(&redis.Options{
		Addr:     cfg.Host,
		Password: cfg.Password,
	})
	return &CacheClient{
		client:        cl,
		keyStore:      make(map[string]int64),
		defaultTTLSec: cfg.DefaultTTLSec,
	}
}

func (c *CacheClient) Set(ctx context.Context, key string, data any, ttl *int64) error {
	var t int64
	if ttl == nil {
		t = c.defaultTTLSec
	} else {
		t = *ttl
	}
	bt, err := json.Marshal(data)
	if err != nil {
		return err
	}
	dur := time.Second * time.Duration(t)
	err = c.client.Set(ctx, key, bt, dur).Err()
	if err != nil {
		return err
	}
	c.keyStoreMu.Lock()
	c.keyStore[key] = time.Now().Add(dur).Unix()
	c.keyStoreMu.Unlock()
	return nil
}

//  Get(ctx context.Context, key string) ([]byte, error)
//	GetInto(ctx context.Context, key string, t T) (T, error)
//	Del(ctx context.Context, key string) error
//	DelMatch(ctx context.Context, patterns []string) error

func (c *CacheClient) Get(ctx context.Context, key string) ([]byte, error) {
	res, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, iCache.ErrCacheNotFound
		}
		return nil, err
	}
	return []byte(res), nil
}

func GetInto[T any](ctx context.Context, c *CacheClient, key string, t T) (*T, error) {
	res, err := c.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(res, &t); err != nil {
		return nil, err
	}
	return &t, nil
}

func (c *CacheClient) Del(ctx context.Context, key string) error {
	err := c.client.Del(ctx, key).Err()
	if err != nil {
		return err
	}
	c.keyStoreMu.Lock()
	delete(c.keyStore, key)
	c.keyStoreMu.Unlock()
	return nil
}

func (c *CacheClient) DelMatch(ctx context.Context, patterns []string) error {
	toDel := make([]string, 0)
	c.keyStoreMu.Lock()
	for k, _ := range c.keyStore {
		for _, p := range patterns {
			if matched, _ := filepath.Match(p, k); matched {
				toDel = append(toDel, k)
			}
		}
	}
	c.keyStoreMu.Unlock()
	if err := c.client.Del(ctx, toDel...).Err(); err != nil {
		return err
	}
	c.keyStoreMu.Lock()
	for _, k := range toDel {
		delete(c.keyStore, k)
	}
	return nil
}

func GetOrSet[D any](ctx context.Context, c *CacheClient, key string, fn func(ctx context.Context) (*D, error), ttlSec *int64) (*D, error) {
	var d D
	r, err := GetInto(ctx, c, key, d)
	if err != nil {
		if !errors.Is(err, iCache.ErrCacheNotFound) {
			// record metric
		}
		c.log.Printf("failed to get from cache: %v", err)
	}
	if r != nil {
		return r, nil
	}
	data, err := fn(ctx)
	if err != nil {
		return nil, err
	}
	var ttl int64
	if ttlSec != nil {
		ttl = *ttlSec
	} else {
		ttl = c.defaultTTLSec
	}
	if err := c.Set(ctx, key, data, &ttl); err != nil {
		// record metric
		c.log.Printf("failed to set cache key value: %v", err)
	}
	return data, nil
}
