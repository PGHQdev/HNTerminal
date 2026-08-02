# 7. Item rate limiter counts cache misses only

Status: Accepted

## Context

The per-client rate limiter on `/api/item/{id}` (`newRateLimiter(30, 6)`) existed to
protect Algolia from a live-following reader hammering the comment-tree endpoint. It was
applied as middleware wrapping `itemHandler`, so it counted every request — including
reads served from the Redis cache, which never touch Algolia. A live-follow pane that
revisited an already-cached item within the 10-minute `itemTTL` could 429 even though no
upstream work was being done. The limiter was gating Redis, the thing it was not built to
protect.

`/api/search` shared that same item limiter (`backend/main.go`). Search is uncached —
every request is a real Algolia hit — so the limit genuinely protected the upstream there,
and raising the shared bucket to relieve cached item reads would have quadrupled
unprotected per-IP search throughput at Algolia. A plain raise was therefore rejected in
the live-follow grilling session (issue 05).

## Decision

Restructure `itemHandler` so the Redis cache check precedes token consumption
(ADR-0004: cache is never the source of truth):

- **Cache hit → serve, no token.** The cache is read on the fast path before the rate
  limiter is consulted, so a served-from-cache read costs zero tokens and zero upstream
  work.
- **Cache miss → consume a token, then fetch.** On a miss, `itemHandler` calls the
  limiter's `allow` itself (429 with `Retry-After: 60` when the bucket is empty) and only
  then singleflights the Algolia fetch as before. The cache is re-checked inside the
  singleflight so a concurrent miss that just filled the entry does not trigger a second
  fetch.
- **Item limiter values stay 30/min, burst 6** — they now govern misses only.
- **`/api/search` is split onto its own `newRateLimiter(30, 6)`**, applied via the
  existing middleware. Its behavior is unchanged: every request is a real Algolia hit, so
  the limit still genuinely protects the upstream, and it no longer shares a bucket with
  item reads.
- **Metrics/logging unchanged.** A miss-driven 429 still logs `event=rate_limit_reject`
  and increments `metrics.rateLimitRejects` via the `onReject` callback, exactly as the
  middleware did.

Semantic principle, recorded here so future changes inherit it: **the item rate limiter
protects Algolia, not Redis.** Cached reads are free; only upstream work costs a token.

## Consequences

- A live-following reader revisiting cached items within `itemTTL` no longer 429s in
  normal use — the limiter now reflects real upstream cost.
- Item and search buckets are independent, so a burst of item misses cannot starve search
  (or vice versa).
- The limiter is no longer applied as middleware on `/api/item/{id}`; it is applied inside
  `itemHandler`, after the cache check. All other rate-limited routes keep using
  `rateLimitMiddleware` unchanged.
- The token-bucket implementation, refill math, and per-client eviction are untouched.

## Alternatives considered

- **Raise the shared item/search bucket to 120/min, burst 20.** Rejected: symmetric with
  the section endpoints but would quadruple unprotected per-IP search throughput at
  Algolia, since search is uncached.
- **Keep counting cache hits.** Rejected: it 429s a live-follow pane on free reads, which
  is the bug the live-follow work set out to fix.

## References

- Issue: `.scratch/layout-switcher/issues/07-backend-miss-only-rate-limiter.md`
- Spec (decision): `.scratch/layout-switcher/issues/05-backend-readiness-for-live-follow.md`
- ADR-0004 (Redis as ephemeral cache only), ADR-0005 (Algolia for search)
