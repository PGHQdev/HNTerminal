package main

import (
	"context"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

// sectionTTL bounds how stale a served section payload can be. The polled
// section (top) is overwritten every tick, so its cache is always tick-fresh;
// this TTL is the real staleness bound for the read-through sections, which no
// poller refreshes — their velocity/controversy freeze until the entry expires.
const sectionTTL = 5 * time.Minute

// cache is the ephemeral read cache (ADR-0004). It is never the source of
// truth: every method treats an absent or unreachable Redis as a plain miss, so
// the reader keeps working — reassembling from source — with Redis down or gone.
type cache struct {
	rdb *redis.Client
}

// newCache dials Redis, or returns nil (cache disabled) when addr is empty —
// e.g. local dev or tests with no Redis. A nil *cache is a valid receiver.
func newCache(addr string) *cache {
	if addr == "" {
		return nil
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	// One-time reachability check: surfaces a bad REDIS_ADDR or a down Redis at
	// startup (otherwise every request silently degrades to full reassembly).
	// Non-fatal — go-redis reconnects lazily once Redis is up.
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Printf("cache: redis at %s unreachable, serving uncached until it recovers: %v", addr, err)
	}
	return &cache{rdb: rdb}
}

func sectionKey(section string) string { return "list:" + section }

// getSection returns the cached payload, or nil on miss / disabled cache /
// Redis error — the caller reassembles from source on nil.
func (c *cache) getSection(ctx context.Context, section string) []byte {
	if c == nil {
		return nil
	}
	b, err := c.rdb.Get(ctx, sectionKey(section)).Bytes()
	if err != nil {
		return nil // redis.Nil (miss) or any transport error — both mean "assemble"
	}
	return b
}

// setSection caches a payload under a short TTL. Best-effort: a nil cache or a
// write failure is ignored, since the payload is already being served anyway.
func (c *cache) setSection(ctx context.Context, section string, payload []byte) {
	if c == nil {
		return
	}
	c.rdb.Set(ctx, sectionKey(section), payload, sectionTTL)
}
