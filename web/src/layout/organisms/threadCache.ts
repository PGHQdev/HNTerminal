// Module-level session LRU behind the Split Reader discussion pane.
//
// Lives at module scope so it SURVIVES layout switches — switching to Classic
// Grid and back does not refetch threads the reader already warmed. Shares its
// 10-minute clock with the Redis `itemTTL` and the service worker's item-route
// max age (tickets 05/08), so a pane-warmed thread also makes the detail modal
// instant via the SW CacheFirst route.
//
// The factory form keeps the LRU/TTL logic unit-testable with an injected clock
// without leaking test hooks into the production singleton.

import type { ItemDetail } from "./threadView";

export const THREAD_CACHE_MAX = 60;
export const THREAD_CACHE_TTL = 10 * 60 * 1000; // 10 minutes, mirroring backend itemTTL.

export type ThreadCache = {
  get(id: number): ItemDetail | undefined;
  set(id: number, detail: ItemDetail): void;
  has(id: number): boolean;
  size(): number;
  clear(): void;
};

export function createThreadCache(opts?: {
  max?: number;
  ttl?: number;
  now?: () => number;
}): ThreadCache {
  const max = opts?.max ?? THREAD_CACHE_MAX;
  const ttl = opts?.ttl ?? THREAD_CACHE_TTL;
  const now = opts?.now ?? (() => Date.now());
  const cache = new Map<number, { detail: ItemDetail; at: number }>();

  return {
    get(id: number) {
      const entry = cache.get(id);
      if (!entry) return undefined;
      if (now() - entry.at > ttl) {
        cache.delete(id);
        return undefined;
      }
      // Refresh recency: delete + re-insert moves the entry to the end (most
      // recently used). Map preserves insertion order, so the oldest entry is
      // the first to evict.
      cache.delete(id);
      cache.set(id, entry);
      return entry.detail;
    },
    set(id: number, detail: ItemDetail) {
      cache.delete(id);
      cache.set(id, { detail, at: now() });
      while (cache.size > max) {
        const oldest = cache.keys().next().value;
        if (oldest === undefined) break;
        cache.delete(oldest);
      }
    },
    has(id: number) {
      const entry = cache.get(id);
      if (!entry) return false;
      if (now() - entry.at > ttl) {
        cache.delete(id);
        return false;
      }
      return true;
    },
    size() {
      return cache.size;
    },
    clear() {
      cache.clear();
    },
  };
}

// The production singleton — one per session, module-scoped.
export const threadCache: ThreadCache = createThreadCache();
