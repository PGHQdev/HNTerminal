import type { Story } from "./types";

// Signal rail selectors (second column zoning — CONTEXT.md "Zoning"). Each
// selector is a read over the already-loaded section rows: no extra fetches,
// no new backend work. Limits are small by design — the rail is scanning
// furniture, not a second front page.

export const RAIL_LIMIT = 6;

/** Comments-to-points ratio, sorted descending. Flame-war radar: high
 *  engagement relative to score means the thread is where the action is. */
export function selectControversy(rows: Story[], limit = RAIL_LIMIT): Story[] {
  return rows
    .filter((s) => s.descendants >= 10 && s.score >= 5)
    .map((story, index) => ({ story, index }))
    .sort((a, b) => {
      if (b.story.controversy !== a.story.controversy)
        return b.story.controversy - a.story.controversy;
      return a.index - b.index;
    })
    .slice(0, limit)
    .map(({ story }) => story);
}

/**
 * Breakout newcomers: absolute monsters forming right now. Percentile ≥ 95
 * against the section corpus AND fresh (< 6h old). Empty when nothing's
 * breaking out — that's a feature, it keeps the rail honest.
 */
export function selectBreakout(rows: Story[], limit = 3): Story[] {
  const sixHoursAgo = (Date.now() / 1000) - 6 * 3600;
  return rows
    .filter((s) => (s.percentile ?? 0) >= 95 && s.time > sixHoursAgo)
    .map((story, index) => ({ story, index }))
    .sort((a, b) => {
      if (b.story.score !== a.story.score) return b.story.score - a.story.score;
      return a.index - b.index;
    })
    .slice(0, limit)
    .map(({ story }) => story);
}

export type DomainMover = { domain: string; count: number };

/** Domain frequency over the loaded list: which source is dominating the
 *  section right now. Not "what's hot" — "where is everything coming from". */
export function selectDomainMovers(rows: Story[], limit = 6): DomainMover[] {
  const counts = new Map<string, number>();
  for (const s of rows) {
    const d = domOf(s.url);
    if (!d) continue;
    counts.set(d, (counts.get(d) ?? 0) + 1);
  }
  return [...counts.entries()]
    .filter(([, count]) => count >= 2)
    .sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
    .slice(0, limit)
    .map(([domain, count]) => ({ domain, count }));
}

/**
 * Unanswered asks: high demand (score), nobody's helped yet (few comments).
 * Score-per-comment ordering, with a hard cap on comments so "answered but
 * busy" threads don't crowd it out. Only meaningful when the section payload
 * contains Ask items — callers scope it to the Ask section.
 */
export function selectUnansweredAsks(rows: Story[], limit = 5): Story[] {
  return rows
    .filter((s) => s.score >= 10 && s.descendants <= 3)
    .map((story, index) => ({ story, index, ratio: story.score / Math.max(1, story.descendants) }))
    .sort((a, b) => {
      if (b.ratio !== a.ratio) return b.ratio - a.ratio;
      return a.index - b.index;
    })
    .slice(0, limit)
    .map(({ story }) => story);
}

function domOf(url?: string): string {
  if (!url) return "";
  try {
    return new URL(url).hostname.replace(/^www\./, "");
  } catch {
    return "";
  }
}
