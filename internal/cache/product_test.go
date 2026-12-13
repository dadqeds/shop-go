package cache

import (
	"context"
	"os"
	"testing"
	"time"

	"shop/internal/model"
)

func TestProductCacheLifecycle(t *testing.T) {
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		t.Skip("set TEST_REDIS_URL to run Redis integration tests")
	}
	cache, err := NewProducts(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cache.Close() })
	id := time.Now().UnixNano()
	ctx := context.Background()
	t.Cleanup(func() { cache.client.Del(ctx, productKey(id)) })
	calls := 0
	load := func() (*model.Product, error) { calls++; return &model.Product{ID: id, Stock: calls}, nil }
	assertStock := func(want int) {
		t.Helper()
		product, err := cache.Get(ctx, id, load)
		if err != nil || product == nil || product.Stock != want {
			t.Fatalf("product=%+v err=%v want stock=%d", product, err, want)
		}
	}
	assertStock(1)
	assertStock(1)
	ttl, err := cache.client.TTL(ctx, productKey(id)).Result()
	if err != nil || ttl < 119*time.Second || ttl > 120*time.Second {
		t.Fatalf("TTL=%v err=%v", ttl, err)
	}
	cache.Invalidate(ctx, id)
	assertStock(2)
	if err := cache.client.PExpire(ctx, productKey(id), time.Millisecond).Err(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	assertStock(3)
	down, err := NewProducts(url)
	if err != nil {
		t.Fatal(err)
	}
	if err := down.Close(); err != nil {
		t.Fatal(err)
	}
	product, err := down.Get(ctx, id, load)
	if err != nil || product == nil || product.Stock != 4 {
		t.Fatalf("fallback: product=%+v err=%v", product, err)
	}
}
