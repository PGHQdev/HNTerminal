# 1. Go + chi single-process backend

Status: Accepted

## Context

The backend is I/O-bound — the bottleneck is HN's network, not local compute. It must serve
the read API and run the poller, both of which fan out to fetch many HN items concurrently.
It runs on a shared always-on VPS, so a small memory footprint matters.

## Decision

Go with the chi router, as a single process serving both the read API and the poller.
Concurrency is bounded fan-out with `errgroup` plus a semaphore for the poller's per-tick
fetches.

## Consequences

- Small memory footprint, fast cold start, a concurrency model that fits fan-out and polling.
- No shared types with the frontend — acceptable, because the backend assembles data
  server-side, which neutralizes that benefit anyway.

## Alternatives considered

- **Node** — set aside despite shared types; the backend assembles data server-side, so shared
  types buy little.
- **Rust / Elixir** — viable, but cost development time or memory the product does not need to
  spend. At an I/O-bound workload the language barely affects latency.
