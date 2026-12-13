package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"shop/internal/middleware"
	"shop/internal/model"

	"github.com/redis/go-redis/v9"
)

const productTTL = 2 * time.Minute

type Products struct{ client *redis.Client }

func NewProducts(url string) (*Products, error) {
	if url == "" {
		return &Products{}, nil
	}
	options, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	options.DialTimeout = 250 * time.Millisecond
	options.ReadTimeout = 250 * time.Millisecond
	options.WriteTimeout = 250 * time.Millisecond
	options.MaxRetries = -1
	return &Products{client: redis.NewClient(options)}, nil
}

func (p *Products) Close() error {
	if p.client == nil {
		return nil
	}
	return p.client.Close()
}

func (p *Products) Get(ctx context.Context, id int64, load func() (*model.Product, error)) (*model.Product, error) {
	if p.client == nil {
		return load()
	}
	key := productKey(id)
	raw, err := p.client.Get(ctx, key).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		warn(ctx, "cache.get", id, err)
		return load()
	}
	if product := decode(raw); product != nil {
		return product, nil
	}
	var product *model.Product
	var loadErr error
	loaded := false
	err = p.client.Watch(ctx, func(tx *redis.Tx) error {
		raw, err := tx.Get(ctx, key).Result()
		if err != nil && !errors.Is(err, redis.Nil) {
			return err
		}
		if product = decode(raw); product != nil {
			loaded = true
			return nil
		}
		product, loadErr = load()
		loaded = true
		if loadErr != nil || product == nil {
			return nil
		}
		value, err := json.Marshal(product)
		if err != nil {
			return err
		}
		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			pipe.Set(ctx, key, value, productTTL)
			return nil
		})
		return err
	}, key)
	// A concurrent invalidation won the race. Read PostgreSQL again rather than fill stale data.
	if errors.Is(err, redis.TxFailedErr) {
		return load()
	}
	if err != nil {
		warn(ctx, "cache.fill", id, err)
	}
	if loaded {
		return product, loadErr
	}
	return load()
}

func (p *Products) Invalidate(ctx context.Context, id int64) {
	if p.client == nil {
		return
	}
	// A marker also invalidates a concurrent WATCH when the card was absent.
	if err := p.client.Set(ctx, productKey(id), "", productTTL).Err(); err != nil {
		warn(ctx, "cache.invalidate", id, err)
	}
}

func decode(value string) *model.Product {
	if value == "" {
		return nil
	}
	var product model.Product
	if err := json.Unmarshal([]byte(value), &product); err != nil {
		return nil
	}
	return &product
}

func productKey(id int64) string { return fmt.Sprintf("shop:v2:product:%d", id) }

func warn(ctx context.Context, stage string, id int64, err error) {
	slog.WarnContext(ctx, "сбой кэша товара", "stage", stage, "request_id", middleware.RequestID(ctx), "product_id", id, "error", middleware.SafeError(err))
}
