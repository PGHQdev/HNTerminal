import { hostname } from "./format";
import type { Story } from "./types";

export const SORTABLE_KEYS = ["title", "score", "velocity", "comments", "age", "domain"] as const;
export type SortKey = (typeof SORTABLE_KEYS)[number];
export type SortDir = "asc" | "desc";

// null = feed order (the "#" column). Sorting is a client-side lens over the
// loaded list; it never triggers a fetch and never reorders the underlying
// section data.
export type SortState = { key: SortKey; dir: SortDir } | null;

// First click on a column takes its natural direction (numbers: biggest
// first; text: A→Z); a second click on the same column reverses it.
export function nextSort(current: SortState, key: SortKey): SortState {
  if (!current || current.key !== key) return { key, dir: defaultDir(key) };
  return { key, dir: current.dir === "asc" ? "desc" : "asc" };
}

export function defaultDir(key: SortKey): SortDir {
  return key === "title" || key === "domain" ? "asc" : "desc";
}

const COLLATOR = new Intl.Collator(undefined, { sensitivity: "base", numeric: true });

function valueOf(s: Story, key: SortKey): string | number {
  switch (key) {
    case "title": return s.title;
    case "score": return s.score;
    case "velocity": return s.velocity;
    case "comments": return s.descendants;
    // "age" sorts by publication time: ascending = oldest first.
    case "age": return s.time;
    case "domain": return hostname(s.url) ?? "";
  }
}

// Stable sort: equal rows keep feed order.
export function sortStories(rows: Story[], sort: SortState): Story[] {
  if (!sort) return rows;
  const { key, dir } = sort;
  const sign = dir === "asc" ? 1 : -1;
  return rows
    .map((s, i) => ({ s, i }))
    .sort((a, b) => {
      const va = valueOf(a.s, key);
      const vb = valueOf(b.s, key);
      const cmp =
        typeof va === "number" && typeof vb === "number"
          ? va - vb
          : COLLATOR.compare(String(va), String(vb));
      return cmp !== 0 ? sign * cmp : a.i - b.i;
    })
    .map((w) => w.s);
}
