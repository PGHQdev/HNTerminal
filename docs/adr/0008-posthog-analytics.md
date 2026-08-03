# 8. PostHog for product analytics

Status: Accepted

## Context

HNTerminal has zero user-facing analytics. The only metrics are internal Go
runtime counters served via `/internal/metrics` and polled during deploys.
We have no visibility into:

- Which sections users actually read
- Whether the intelligence layer (velocity, heat, controversy) is noticed
- How users navigate (keyboard vs mouse)
- Which surfaces cause errors or friction
- Whether the Split Reader layout is used
- Theme preferences by visitors

Without this data, every product decision is guesswork. We need a product
analytics platform that respects user privacy, is easy to integrate across
the full stack (frontend SPA, Go backend, browser extension), and can be
self-hosted or use cloud.

## Decision

Use **PostHog** for product analytics.

- **Frontend**: `posthog-js` npm package, initialized from
  `VITE_PUBLIC_POSTHOG_KEY` env var. Tracking is automatic for core events
  (section views, story opens, searches, theme/layout changes, errors) and
  opt-out is available via `:analytics off` command and localStorage key.

- **Backend**: `github.com/posthog/posthog-go`, initialized from
  `POSTHOG_API_KEY` + `POSTHOG_HOST` env vars. Tracks sampled request
  patterns, poller health, cache misses, rate-limit hits, and upstream errors.

- **Extension**: `posthog-js` in the extension's background script for
  installation and write-action events (future).

Key design choices:

- **All env vars are optional.** The public project token is baked into the
  code as the default (2026-08-03 amendment — originally "no key → no-op",
  which shipped a keyless prod build because the deploy host `.env` was never
  wired). Production SPA builds and the backend default to the baked token;
  dev SPA builds stay no-op unless `VITE_PUBLIC_POSTHOG_KEY` is set. Kill
  switches: `VITE_PUBLIC_POSTHOG_ENABLED=false` (SPA, build time) and
  `POSTHOG_ENABLED=false` (backend).
- **Privacy-first.** GPC (Global Privacy Control) and Do Not Track are
  respected. Users can opt out via `:analytics off` command.
- **Sampling.** High-frequency backend request events are sampled at 10% by
  default to keep event volume manageable.
- **CSP-compatible.** The edge Caddy CSP (SPA) allows PostHog ingestion hosts
  in `connect-src` (`https://us.i.posthog.com`, `https://eu.i.posthog.com`).
  Backend API CSP also adds `POSTHOG_HOST` when the API key is set. Default
  host is the US ingestion endpoint, not `app.posthog.com`.

## Consequences

- Product decisions shift from guesswork to data-informed.
- New feature work includes the tracking calls (one line per event) as part
  of the implementation.
- Team can use PostHog's feature flags later for gradual rollouts.
- Users who object to analytics can opt out via `:analytics off`.
- The PostHog project token (`phc_*`) is public by design (PostHog's auth
  model) and safe in the client bundle.

## Alternatives considered

- **Plausible / Fathom / Simple Analytics** — privacy-first, cookie-free, but
  client-side only with no Go SDK. Would miss backend and extension events.
- **Google Analytics 4** — rejected on principle (privacy, consent banners,
  ad-tech DNA).
- **Custom SQLite event store** — simpler but no dashboard, no funnels, no
  session replays, no feature flags. Would need a separate frontend to
  visualize.
- **Nothing (continue with internal metrics only)** — the zero-cost option,
  but would keep every product decision blind.
