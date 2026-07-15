package cache

import (
	"net"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
)

func TestRedisCache(t *testing.T) {
	server := miniredis.RunT(t)
	host, port, err := net.SplitHostPort(server.Addr())
	if err != nil {
		t.Fatal(err)
	}
	redisCache := NewRedisCache(host, port, 0)
	t.Cleanup(func() { _ = redisCache.Close() })

	if err := redisCache.Set("string", "value", time.Minute); err != nil {
		t.Fatal(err)
	}
	if got := redisCache.Get("string", "fallback"); got != "value" {
		t.Fatalf("string value = %#v", got)
	}
	if err := redisCache.Set("number", int64(42), time.Minute); err != nil {
		t.Fatal(err)
	}
	if got := redisCache.Get("number", int64(0)); got != int64(42) {
		t.Fatalf("integer value = %#v", got)
	}
	if got := redisCache.Get("missing", "fallback"); got != "fallback" {
		t.Fatalf("missing string = %#v", got)
	}
	if got := redisCache.Get("missing", int64(7)); got != int64(7) {
		t.Fatalf("missing integer = %#v", got)
	}
	if got := redisCache.Get("missing", nil); got != nil {
		t.Fatalf("nil default = %#v", got)
	}

	previous := cache
	cache = redisCache
	t.Cleanup(func() { cache = previous })
	if CacheInst() != redisCache {
		t.Fatal("CacheInst did not return the configured cache")
	}
}
