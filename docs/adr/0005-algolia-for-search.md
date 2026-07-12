# 5. Algolia for search, self-hosted index deferred

Status: Accepted

## Context

Firebase has no search, and a comment tree costs one fetch per node there. Search-shaped
features — full-text search, related stories, clustering, entity work — need a search index,
and comment-heavy features benefit from a one-call tree.

## Decision

Use the Algolia public HN Search API to start, for search, related, clustering, and one-call
comment trees (`/items/:id`). A self-hosted index (Meilisearch or Typesense) is added later,
and only once we are indexing derived data that Algolia does not have.

## Consequences

- Search-shaped features depend on a third party — mitigated because it is free to query.
- A self-hosted index is the documented fallback if the dependency becomes a problem.

## Alternatives considered

- **Self-hosted index now** — deferred; there is no derived data worth indexing yet.
