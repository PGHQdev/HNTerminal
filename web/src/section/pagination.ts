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

export function shouldPrefetchNext(args: {
  cursor: number;
  loadedCount: number;
  loadedPages: number;
  totalPages: number;
  inFlight: boolean;
}): boolean {
  const { cursor, loadedCount, loadedPages, totalPages, inFlight } = args;
  if (inFlight) return false;
  if (loadedPages >= totalPages) return false;
  return cursor >= prefetchThresholdIndex(loadedCount);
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
