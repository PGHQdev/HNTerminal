# 4. Redis as ephemeral cache only

Status: Accepted

## Context

Assembled story lists, comment trees, and favicons need a fast cache. None of it is
authoritative — the durable truth is SQLite (snapshots) and the upstream APIs.

## Decision

Redis holds assembled section payloads, cached comment trees, and favicon references, with
bounded `maxmemory` and eviction on. It is never the source of truth.

Keyspace:

- `hnterminal:list:{section}` — assembled section payloads, short TTL.
- `hnterminal:tree:{item_id}` — cached comment trees, short TTL.
- `hnterminal:favicon:{domain}` — cached favicon references.

## Consequences

- Cache loss is harmless; everything can be reassembled from the durable store and upstream
  APIs.
- Bounded memory keeps the reader a rounding error on the shared box.
