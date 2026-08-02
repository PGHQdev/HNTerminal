# Context: HNTerminal

Ubiquitous language for the project. When an issue title, hypothesis, test name, or
refactor proposal names a domain concept, use the term as defined here. See
`docs/adr/` for the decisions behind the architecture.

## Product framing

- **HNTerminal** — a high-information-density Hacker News reader that renders public
  HN data in a ruled, grid-based layout and layers on computed signals the HN API does not
  provide. The layout is the hook; the **intelligence layer** is the differentiator.
- **The client renders, the server thinks** — any signal needing stored history or
  aggregation lives on the backend. The client is a fast, dense renderer.
- **Density from structure** — density comes from ruled grids, aligned columns, zoning, and
  inline metadata, *not* from shrinking type. Latin text degrades faster than ideographic
  text at small sizes, so the layout does the work.
- **Signal over chrome** — every color, badge, or bar must encode real information; decoration
  that encodes no data is cut.

## Sources

- **Firebase API** — `hacker-news.firebaseio.com/v0`. Canonical source for items, users,
  ranked lists, live updates. `kids` is IDs only; no search.
- **Algolia HN Search API** — `hn.algolia.com/api/v1`. Full-text search, filters, pagination,
  and a one-call nested comment tree via `/items/:id`.

## Intelligence layer

- **Intelligence layer** — the set of derived signals computed server-side (velocity,
  controversy, later clustering/related/entities). The reason the backend, poller, and store
  exist.
- **Poller** — the process that fetches ranked lists on a fixed interval, fans out to fetch
  each item, upserts `stories`, and appends one `score_snapshots` row per story.
- **Score snapshot** — one `(score, comment_count, captured_at)` row per story per poll tick.
  The only durable data in the system; the basis for velocity.
- **Velocity** — change in `score` over elapsed time, computed at read time from recent
  snapshots. Points per hour.
- **Heat** — a function of velocity plus story age. A story climbing fast ranks hotter than a
  stale story with a higher absolute score.
- **Rising** — a story with high velocity relative to its age; surfaced in the second column.
- **Controversy signal** — primarily the **comments-to-points ratio** (comments exceeding
  score suggests a flame war), secondarily reply-chain depth. Heuristic first; a classifier
  only on demonstrated misfire. Sentiment ≠ controversy: unanimous disapproval is consensus,
  not division.

## Feasibility tiers

Every feature is tagged by how it can be built:

- **Tier A** — direct from the API, render only.
- **Tier B** — derivable from API data, but needs fan-out fetches, aggregation, or stored
  history.
- **Tier C** — needs an external service (Algolia, GitHub, arXiv, an LLM, or an article fetch).
- **Tier D** — impossible; the datum does not exist. Documented only to mark the boundary
  (e.g. up/down vote split — HN publishes only a net `score`).

## Layout vocabulary

- **Section** — one of Top, New, Best, Ask, Show, Jobs; each backed by a Firebase list
  endpoint.
- **Ruled grid** — the aligned-column story list: rank, title, points, comments, age, domain,
  submitter.
- **Zoning** — using the dead horizontal margin for a second column (rising, active threads).
- **Compression mode** — one line per story, all metadata inline.
- **Terminal mode** — ultra-dense, 100+ headlines per screen. Carried by virtualization.

### Switchable layouts

- **Layout** — one registered way to render the story list and its companion surfaces;
  the unit the layout switcher switches. An entry has an id, a display name, a view
  component, and a keymap. **Classic Grid** and **Split Reader** form the initial roster.
- **Layout registry** — the module listing the roster (theme-registry precedent:
  `themes.ts`). Layouts are views over shared App state — section, cursor, rows — never
  owners of it.
- **Layout preference** — the persisted global layout selection. Storage key
  `hnterminal:layout`, default Classic Grid, mirrored to a `data-layout` attribute for
  CSS. Unknown stored ids fall back to the default.
- **Global keys** — keys App handles identically in every layout (`/`, `s`, `:`, `?`,
  `t`, `L`, `[`/`]`). **Layout-owned keys** — keys the active layout's keymap interprets
  (`j`/`k`, `a`/`o`/`Enter`, and layout-specific additions like `h`/`l`).
- **Split Reader** — the two-pane layout: story list left, **discussion pane** right.
  The pane **live-follows** the cursor: a 350ms debounce, aborted on cursor move, then
  one `/api/item/:id` call. **Pane focus** (`h`/`l`) decides whether `j`/`k` move the
  list cursor or scroll the thread. The detail modal remains the only write/focus mode
  in both layouts.
- **Thread cache** — the module-level session LRU (capacity 60, 10-min TTL) behind the
  discussion pane, surviving layout switches. Shares its 10-minute clock with the
  Redis `itemTTL` and the service worker's item-route max age.
- **Medal coloring** — weighting or tinting a row by score so a 1000-point story does not read
  identically to a 2-point one.
