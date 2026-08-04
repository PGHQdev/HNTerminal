package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	// sectionTTL bounds how stale a served section payload can be. The polled
	// section (top) is overwritten every tick, so its cache is always
	// tick-fresh; this TTL is the real staleness bound for the read-through
	// sections, which no poller refreshes — their velocity/controversy freeze
	// until the entry expires.
	sectionTTL = 5 * time.Minute
	itemTTL    = 10 * time.Minute

	// searchTTL is short: results for a repeated query (launch-day crowds
	// searching the same terms) can be a couple of minutes stale without
	// anyone noticing, and it keeps per-request Algolia calls off the hot path.
	searchTTL = 2 * time.Minute

	// faviconTTL is long: a site's favicon changes rarely, a stale one is only
	// cosmetic, and each cached icon is sub-KB — so hold them for weeks and let
	// LRU eviction, not the clock, reclaim the cold ones under memory pressure.
	faviconTTL = 30 * 24 * time.Hour

	// faviconMissTTL is short: a domain with no icon today may gain one, so we
	// remember the miss only long enough to stop hammering the provider on every
	// render — not so long that a new favicon stays hidden for a week.
	faviconMissTTL = 6 * time.Hour
)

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

// get returns a cached value, or nil on miss / disabled cache / Redis error —
// the caller reassembles from source on nil. set is best-effort: a nil cache or
// a write failure is ignored, since the value is already being served anyway.
func (c *cache) get(ctx context.Context, key string) []byte {
	if c == nil {
		return nil
	}
	b, err := c.rdb.Get(ctx, key).Bytes()
	if err != nil {
		metrics.cacheMisses.Add(1)
		// Determine cache type for analytics.
		cacheType := "unknown"
		switch {
		case strings.HasPrefix(key, "hnterminal:list:"):
			cacheType = "section"
		case strings.HasPrefix(key, "hnterminal:tree:v4:"):
			cacheType = "item"
		case strings.HasPrefix(key, "hnterminal:favicon:"):
			cacheType = "favicon"
		case strings.HasPrefix(key, "hnterminal:search:"):
			cacheType = "search"
		}
		trackCacheMiss(cacheType)
		if err != redis.Nil {
			metrics.cacheErrors.Add(1)
			log.Printf("event=cache_read_error key=%s err=%v", key, err)
		}
		return nil // redis.Nil (miss) or any transport error — both mean "reassemble"
	}
	metrics.cacheHits.Add(1)
	return b
}

func (c *cache) set(ctx context.Context, key string, val []byte, ttl time.Duration) {
	if c == nil {
		return
	}
	if err := c.rdb.Set(ctx, key, val, ttl).Err(); err != nil {
		metrics.cacheErrors.Add(1)
		log.Printf("event=cache_write_error key=%s err=%v", key, err)
	}
}

func sectionKey(section string) string { return "hnterminal:list:" + section }
func faviconKey(domain string) string  { return "hnterminal:favicon:" + domain }

func (c *cache) getSection(ctx context.Context, section string) []byte {
	return c.get(ctx, sectionKey(section))
}
func (c *cache) setSection(ctx context.Context, section string, payload []byte) {
	c.set(ctx, sectionKey(section), payload, sectionTTL)
}

func (c *cache) getFavicon(ctx context.Context, domain string) []byte {
	return c.get(ctx, faviconKey(domain))
}
func (c *cache) setFavicon(ctx context.Context, domain string, icon []byte) {
	c.set(ctx, faviconKey(domain), icon, faviconTTL)
}

// setFaviconMiss records "this domain has no icon" as an empty value under a
// short TTL, so a subsequent getFavicon returns non-nil-but-empty (a known
// miss) instead of nil (fetch again).
func (c *cache) setFaviconMiss(ctx context.Context, domain string) {
	c.set(ctx, faviconKey(domain), []byte{}, faviconMissTTL)
}

// Version the serialized detail payload so newly added derived fields never
// remain hidden behind an older cached representation.
func itemKey(id int) string { return fmt.Sprintf("hnterminal:tree:v4:%d", id) }

func (c *cache) getItem(ctx context.Context, id int) []byte {
	return c.get(ctx, itemKey(id))
}

func (c *cache) setItem(ctx context.Context, id int, payload []byte) {
	c.set(ctx, itemKey(id), payload, itemTTL)
}

func searchKey(q string, page int) string {
	return fmt.Sprintf("hnterminal:search:v1:%d:%s", page, strings.ToLower(q))
}

func (c *cache) getSearch(ctx context.Context, q string, page int) []byte {
	return c.get(ctx, searchKey(q, page))
}

func (c *cache) setSearch(ctx context.Context, q string, page int, payload []byte) {
	c.set(ctx, searchKey(q, page), payload, searchTTL)
}

func (c *cache) close() error {
	if c == nil || c.rdb == nil {
		return nil
	}
	return c.rdb.Close()
}
