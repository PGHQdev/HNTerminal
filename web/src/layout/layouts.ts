// PROTOTYPE-ish stub that is expected to survive into implementation — the
// registry data shape and ids are the decision under test here
// (.scratch/layout-switcher/issues/04-picker-and-command-surface-stub.md).
// Components land separately; this module holds only ids + display metadata,
// the themes.ts precedent.

export const LAYOUT_IDS = ["classic-grid", "split-reader"] as const;
export type LayoutId = (typeof LAYOUT_IDS)[number];

export type LayoutDefinition = {
  id: LayoutId;
  name: string;
  tagline: string;
  hint: string;
};

export const DEFAULT_LAYOUT: LayoutId = "classic-grid";

export const LAYOUTS: readonly LayoutDefinition[] = [
  {
    id: "classic-grid",
    name: "Classic Grid",
    tagline: "ruled grid, fastest scan",
    hint: "j/k move · Enter thread",
  },
  {
    id: "split-reader",
    name: "Split Reader",
    tagline: "list + discussion pane, thread follows the cursor",
    hint: "h/l pane · j/k scroll",
  },
];

const LAYOUT_ID_SET = new Set<string>(LAYOUT_IDS);

export function isLayoutId(value: unknown): value is LayoutId {
  return typeof value === "string" && LAYOUT_ID_SET.has(value);
}

export function findLayout(id: LayoutId): LayoutDefinition {
  return LAYOUTS.find((l) => l.id === id) ?? LAYOUTS[0];
}
