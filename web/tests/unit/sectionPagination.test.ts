import { expect, test } from "bun:test";
import {
  appendStories,
  prefetchThresholdIndex,
  shouldPrefetchNext,
} from "../../src/section/pagination";

test("prefetch threshold is second-to-last page band", () => {
  expect(prefetchThresholdIndex(100)).toBe(0);
  expect(prefetchThresholdIndex(200)).toBe(0);
  expect(prefetchThresholdIndex(300)).toBe(100);
  expect(prefetchThresholdIndex(500)).toBe(300);
});

test("shouldPrefetchNext respects bounds and in-flight", () => {
  expect(
    shouldPrefetchNext({
      cursor: 0,
      loadedCount: 100,
      loadedPages: 1,
      totalPages: 5,
      inFlight: false,
    }),
  ).toBe(true);
  expect(
    shouldPrefetchNext({
      cursor: 0,
      loadedCount: 100,
      loadedPages: 1,
      totalPages: 5,
      inFlight: true,
    }),
  ).toBe(false);
  expect(
    shouldPrefetchNext({
      cursor: 50,
      loadedCount: 500,
      loadedPages: 5,
      totalPages: 5,
      inFlight: false,
    }),
  ).toBe(false);
});

test("appendStories skips duplicate ids", () => {
  const a = [{ id: 1 } as any, { id: 2 } as any];
  const b = [{ id: 2 } as any, { id: 3 } as any];
  expect(appendStories(a, b).map((s) => s.id)).toEqual([1, 2, 3]);
});