import { DEFAULT_LAYOUT, isLayoutId, type LayoutId } from "./layouts";

export const LAYOUT_STORAGE_KEY = "hnterminal:layout";

export type LayoutRoot = { dataset: { layout?: string } };
export type LayoutStorage = {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
};

export function createLayoutPreference({
  root,
  storage,
}: {
  root: LayoutRoot;
  storage: LayoutStorage;
}) {
  let current: LayoutId = isLayoutId(root.dataset.layout) ? root.dataset.layout : DEFAULT_LAYOUT;
  if (!isLayoutId(root.dataset.layout)) {
    try {
      const stored = storage.getItem(LAYOUT_STORAGE_KEY);
      current = isLayoutId(stored) ? stored : DEFAULT_LAYOUT;
    } catch {
      current = DEFAULT_LAYOUT;
    }
  }
  root.dataset.layout = current;

  return {
    get current(): LayoutId {
      return current;
    },
    select(next: LayoutId) {
      current = next;
      root.dataset.layout = next;
      try {
        storage.setItem(LAYOUT_STORAGE_KEY, next);
      } catch {
        // Layout application remains usable when persistence is unavailable.
      }
    },
  };
}
