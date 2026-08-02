import type { Story } from "../layout/types";

export const SECTION_PAGE_SIZE = 100;
export const SECTION_MAX_PAGES = 5;

export type SectionPageResponse = {
  stories: Story[];
  page: number;
  pageSize: number;
  total: number;
  totalPages: number;
  hasMore: boolean;
};

export function prefetchThresholdIndex(
  loadedCount: number,
  pageSize = SECTION_PAGE_SIZE,
): number {
  return Math.max(0, loadedCount - 2 * pageSize);
}

// `progress` is an index into the accumulated (unfiltered) list — see
// accumulatedProgress, which reconciles cursor and scroll positions with that
// coordinate space.
export function shouldPrefetchNext(args: {
  progress: number;
  loadedCount: number;
  loadedPages: number;
  totalPages: number;
  inFlight: boolean;
}): boolean {
  const { progress, loadedCount, loadedPages, totalPages, inFlight } = args;
  if (inFlight) return false;
  if (loadedPages >= totalPages) return false;
  return progress >= prefetchThresholdIndex(loadedCount);
}

// How far the reader has got, expressed as an accumulated-list index.
//
// The keyboard cursor and the last visible row both index the *rendered* rows,
// which are topic-filtered, while the prefetch threshold counts accumulated
// stories — comparing the two directly stalls pagination whenever a filter is
// on. `filteredIndices` maps each rendered row back to its accumulated
// position; pass null when no filter is active. Once the filtered rows are
// exhausted the reader is reported at the end of the loaded list, because only
// another page can yield more matching rows.
export function accumulatedProgress(args: {
  cursor: number;
  lastVisible: number;
  loadedCount: number;
  filteredIndices: number[] | null;
}): number {
  const { cursor, lastVisible, loadedCount, filteredIndices } = args;
  const reached = Math.max(cursor, lastVisible);
  if (!filteredIndices) return reached;
  if (reached >= filteredIndices.length - 1) return loadedCount;
  return filteredIndices[reached] ?? reached;
}

export function appendStories(existing: Story[], incoming: Story[]): Story[] {
  const seen = new Set(existing.map((s) => s.id));
  const result = [...existing];
  for (const story of incoming) {
    if (!seen.has(story.id)) {
      seen.add(story.id);
      result.push(story);
    }
  }
  return result;
}
