// The layout registry (ticket 02/04). Theme-registry precedent: `themes.ts`.
// Each entry carries the display metadata the picker renders PLUS the view
// component App renders over shared state — layouts are views over App-owned
// signals (section, cursor, rows), never owners of them. The id set and the
// metadata shape were the ticket-04 decision under test; the component slot
// fills in at ticket 09.

import type { Component } from "solid-js";
import type { LayoutProps } from "./types";
import { ClassicGrid } from "./organisms/ClassicGrid";
import { SplitReader } from "./organisms/SplitReader";

export const LAYOUT_IDS = ["classic-grid", "split-reader"] as const;
export type LayoutId = (typeof LAYOUT_IDS)[number];

export type LayoutDefinition = {
  id: LayoutId;
  name: string;
  tagline: string;
  hint: string;
  component: Component<LayoutProps>;
};

export const DEFAULT_LAYOUT: LayoutId = "classic-grid";

export const LAYOUTS: readonly LayoutDefinition[] = [
  {
    id: "classic-grid",
    name: "Classic Grid",
    tagline: "ruled grid, fastest scan",
    hint: "j/k move · Enter thread",
    component: ClassicGrid,
  },
  {
    id: "split-reader",
    name: "Split Reader",
    tagline: "list + discussion pane, thread follows the cursor",
    hint: "h/l pane · j/k scroll",
    component: SplitReader,
  },
];

const LAYOUT_ID_SET = new Set<string>(LAYOUT_IDS);

export function isLayoutId(value: unknown): value is LayoutId {
  return typeof value === "string" && LAYOUT_ID_SET.has(value);
}

export function findLayout(id: LayoutId): LayoutDefinition {
  return LAYOUTS.find((l) => l.id === id) ?? LAYOUTS[0];
}
