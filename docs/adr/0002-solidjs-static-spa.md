# 2. SolidJS static SPA, not SolidStart

Status: Accepted

## Context

The product's density is carried by virtualization, not the framework. Navigation between
sections and filters must feel instant, and we do not want to introduce a second server
runtime.

## Decision

SolidJS as a static SPA built with Vite — explicitly **not** SolidStart. Supporting choices:

- **Virtualization:** `@tanstack/solid-virtual`, load-bearing for terminal mode and 100+ rows.
- **Primitives:** Kobalte (or Ark UI) headless components for menus, dialogs, tabs, and
  keyboard navigation, so the CJK-inspired layout keeps full control of markup and CSS.
- **Layout:** hand-rolled CSS with CSS variables for the ruled grid, medal coloring, and heat
  tints. No component library provides this.
- **Router:** `@solidjs/router` for section paths (`/top`, `/new`, `/best`, `/ask`, `/show`,
  `/jobs`). Topic filters and story detail remain in-memory state, not routes. `/` redirects
  to `/top`; unknown paths soft-fallback to `/top`.

## Consequences

- Section switches update the URL (push) so tabs and `[`/`]` are shareable and back/forward works.
- Navigation stays client-side; no per-navigation SSR fetch.
- No SSR runtime to operate alongside the Go backend.

## Alternatives considered

- **SolidStart** — rejected. Its server routes and per-navigation fetching would slow
  navigation and add a second server runtime, both of which we deliberately exclude.
