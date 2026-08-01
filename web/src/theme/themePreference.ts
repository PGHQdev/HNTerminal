import { DEFAULT_THEME, isThemeId, type ThemeId } from "./themes";

export const THEME_STORAGE_KEY = "hnterminal:theme";

export type ThemeRoot = { dataset: { theme?: string } };
export type ThemeStorage = {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
};

export function createThemePreference({
  root,
  storage,
}: {
  root: ThemeRoot;
  storage: ThemeStorage;
}) {
  let current: ThemeId = isThemeId(root.dataset.theme) ? root.dataset.theme : DEFAULT_THEME;
  if (!isThemeId(root.dataset.theme)) {
    try {
      const stored = storage.getItem(THEME_STORAGE_KEY);
      current = isThemeId(stored) ? stored : DEFAULT_THEME;
    } catch {
      current = DEFAULT_THEME;
    }
  }
  root.dataset.theme = current;

  return {
    get current(): ThemeId {
      return current;
    },
    select(next: ThemeId) {
      current = next;
      root.dataset.theme = next;
      try {
        storage.setItem(THEME_STORAGE_KEY, next);
      } catch {
        // Theme application remains usable when persistence is unavailable.
      }
    },
  };
}
