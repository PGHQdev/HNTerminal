# HNTerminal

A dense, keyboard-first Hacker News reader. It adds signals that the HN API does not provide, such as velocity, heat, and controversy.

Live at [hnterminal.com](https://hnterminal.com).

## How it works

A single Go process polls the ranked Hacker News lists on a fixed interval. It stores one score snapshot per story per poll in SQLite, then computes the signals from that history at read time.

- **Velocity:** points per hour, from recent snapshots.
- **Heat:** velocity weighted by story age, so a fast climber ranks above a stale story with a higher score.
- **Controversy:** the comments-to-points ratio.
- **Topic tags:** keyword and domain rules, plus a local MiniLM embedding model.
- **Clusters:** groups of stories about the same subject.

Redis is a cache only. If it is down, the hit rate drops and the results stay correct.

## Stack

| Part | Technology |
|---|---|
| `backend/` | Go, chi, SQLite (WAL), Redis, ONNX embeddings |
| `web/` | SolidJS, TypeScript, Vite, installable PWA |
| `extension/` | MV3 browser extension for HN write actions, not yet enabled in the app |

## Design decisions

The records in [`docs/adr/`](docs/adr/) explain the main choices. [`CONTEXT.md`](CONTEXT.md) defines the project vocabulary. Three good places to start:

- [SQLite instead of Postgres](docs/adr/0003-sqlite-wal-durable-store.md)
- [Redis as an ephemeral cache only](docs/adr/0004-redis-ephemeral-cache-only.md)
- [Rate limits that count only cache misses](docs/adr/0007-miss-only-item-rate-limiting.md)

## Run it locally

You need Go, Bun, and Docker.

```sh
docker compose up --build        # backend on http://localhost:8080
cd web && bun install && bun run dev
```

[`.env.example`](.env.example) lists the optional settings.

## Checks

```sh
make verify
```

This runs the Go tests and vet, the typechecked web build, the extension tests and build, and the Compose validation.
