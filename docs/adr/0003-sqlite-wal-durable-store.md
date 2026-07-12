# 3. SQLite (WAL) as the durable store, Postgres dropped

Status: Accepted

## Context

The only durable data is velocity snapshots and server-side state. The write pattern is a
single poller doing batched inserts every few minutes. The box is shared, so removing a whole
server process is valuable.

## Decision

SQLite in WAL mode as the durable store, via `modernc.org/sqlite` (CGo-free) to keep the
container image minimal and avoid a C toolchain. WAL lets readers run concurrently with the
single writer. Postgres is dropped.

## Consequences

- No separate database process on the shared box; minimal image, no C toolchain.
- Single-writer batched inserts are exactly SQLite's comfort zone.
- Reintroduce Postgres only on a real need: multiple write processes, in-database full-text
  search, or concurrent access from several services.

## Alternatives considered

- **Postgres** — dropped for this workload; reintroduction criteria noted above.
