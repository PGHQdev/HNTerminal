import { describe, expect, test } from "bun:test";
import { createThreadCache, THREAD_CACHE_MAX, THREAD_CACHE_TTL } from "../../src/layout/organisms/threadCache";
import type { ItemDetail } from "../../src/layout/organisms/threadView";

function detail(id: number): ItemDetail {
  return {
    id,
    title: `thread ${id}`,
    points: id,
    by: "x",
    author: { id: "x", created: 1, karma: 1 },
    comments: [],
    controversy: 0,
  };
}

describe("threadCache", () => {
  test("set then get returns the detail (LRU hit)", () => {
    const cache = createThreadCache({ now: () => 0 });
    cache.set(7, detail(7));
    expect(cache.get(7)?.id).toBe(7);
    expect(cache.has(7)).toBe(true);
  });

  test("miss on unknown id", () => {
    const cache = createThreadCache({ now: () => 0 });
    expect(cache.get(999)).toBeUndefined();
    expect(cache.has(999)).toBe(false);
  });

  test("evicts the oldest entry past capacity (LRU)", () => {
    const cache = createThreadCache({ now: () => 0 });
    for (let i = 0; i < THREAD_CACHE_MAX; i++) cache.set(i, detail(i));
    expect(cache.size()).toBe(THREAD_CACHE_MAX);
    // Inserting one more evicts id 0 (the least recently used).
    cache.set(THREAD_CACHE_MAX, detail(THREAD_CACHE_MAX));
    expect(cache.has(0)).toBe(false);
    expect(cache.has(1)).toBe(true);
    expect(cache.has(THREAD_CACHE_MAX)).toBe(true);
    expect(cache.size()).toBe(THREAD_CACHE_MAX);
  });

  test("get refreshes recency so the just-touched entry survives eviction", () => {
    const cache = createThreadCache({ now: () => 0 });
    for (let i = 0; i < THREAD_CACHE_MAX; i++) cache.set(i, detail(i));
    // Touch id 0 — it is now the most recently used; id 1 is oldest instead.
    cache.get(0);
    cache.set(THREAD_CACHE_MAX, detail(THREAD_CACHE_MAX));
    expect(cache.has(0)).toBe(true);
    expect(cache.has(1)).toBe(false);
  });

  test("re-set refreshes recency (no duplicate entry, moves to MRU)", () => {
    const cache = createThreadCache({ now: () => 0 });
    for (let i = 0; i < THREAD_CACHE_MAX; i++) cache.set(i, detail(i));
    cache.set(0, detail(0)); // re-set id 0 → MRU
    cache.set(THREAD_CACHE_MAX, detail(THREAD_CACHE_MAX));
    expect(cache.has(0)).toBe(true);
    expect(cache.has(1)).toBe(false);
    expect(cache.size()).toBe(THREAD_CACHE_MAX);
  });

  test("entries expire after the 10-minute TTL", () => {
    let t = 0;
    const cache = createThreadCache({ now: () => t });
    cache.set(1, detail(1));
    expect(cache.has(1)).toBe(true);
    t = THREAD_CACHE_TTL; // exactly at TTL boundary still valid
    expect(cache.has(1)).toBe(true);
    t = THREAD_CACHE_TTL + 1; // past TTL → expired
    expect(cache.has(1)).toBe(false);
    expect(cache.get(1)).toBeUndefined();
  });

  test("get on an expired entry drops it", () => {
    let t = 0;
    const cache = createThreadCache({ now: () => t });
    cache.set(1, detail(1));
    t = THREAD_CACHE_TTL + 1;
    expect(cache.get(1)).toBeUndefined();
    expect(cache.size()).toBe(0);
  });

  test("clear empties the cache", () => {
    const cache = createThreadCache({ now: () => 0 });
    cache.set(1, detail(1));
    cache.set(2, detail(2));
    cache.clear();
    expect(cache.size()).toBe(0);
    expect(cache.has(1)).toBe(false);
  });
});
