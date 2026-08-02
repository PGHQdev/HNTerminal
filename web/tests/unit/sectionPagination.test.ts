import { expect, test } from "bun:test";
import {
  accumulatedProgress,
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
      progress: 0,
      loadedCount: 100,
      loadedPages: 1,
      totalPages: 5,
      inFlight: false,
    }),
  ).toBe(true);
  expect(
    shouldPrefetchNext({
      progress: 0,
      loadedCount: 100,
      loadedPages: 1,
      totalPages: 5,
      inFlight: true,
    }),
  ).toBe(false);
  expect(
    shouldPrefetchNext({
      progress: 50,
      loadedCount: 500,
      loadedPages: 5,
      totalPages: 5,
      inFlight: false,
    }),
  ).toBe(false);
});

test("shouldPrefetchNext waits until progress reaches the threshold", () => {
  const base = { loadedCount: 300, loadedPages: 3, totalPages: 5, inFlight: false };
  expect(shouldPrefetchNext({ ...base, progress: 99 })).toBe(false);
  expect(shouldPrefetchNext({ ...base, progress: 100 })).toBe(true);
});

test("accumulatedProgress takes the deeper of cursor and scroll", () => {
  expect(
    accumulatedProgress({ cursor: 12, lastVisible: 140, loadedCount: 300, filteredIndices: null }),
  ).toBe(140);
  expect(
    accumulatedProgress({ cursor: 210, lastVisible: 40, loadedCount: 300, filteredIndices: null }),
  ).toBe(210);
});

test("accumulatedProgress maps filtered rows into accumulated coordinates", () => {
  expect(
    accumulatedProgress({ cursor: 1, lastVisible: 0, loadedCount: 300, filteredIndices: [4, 90, 250] }),
  ).toBe(90);
});

test("accumulatedProgress reports end of list once filtered rows run out", () => {
  // Three matches inside page 0: the reader is at the end of what the filter
  // can show, so the next page must still load.
  expect(
    accumulatedProgress({ cursor: 2, lastVisible: 2, loadedCount: 300, filteredIndices: [0, 1, 2] }),
  ).toBe(300);
  expect(
    accumulatedProgress({ cursor: 0, lastVisible: 0, loadedCount: 300, filteredIndices: [] }),
  ).toBe(300);
});

test("a topic filter does not stall prefetch", () => {
  const progress = accumulatedProgress({
    cursor: 0,
    lastVisible: 2,
    loadedCount: 300,
    filteredIndices: [0, 1, 2],
  });
  expect(
    shouldPrefetchNext({ progress, loadedCount: 300, loadedPages: 3, totalPages: 5, inFlight: false }),
  ).toBe(true);
});

test("appendStories skips duplicate ids", () => {
  const a = [{ id: 1 } as any, { id: 2 } as any];
  const b = [{ id: 2 } as any, { id: 3 } as any];
  expect(appendStories(a, b).map((s) => s.id)).toEqual([1, 2, 3]);
});
