import { DEFAULT_FONT, fontStackFor, isFontId, normalizeFontValue } from "./fonts";

export const FONT_STORAGE_KEY = "hnterminal:font";

// Unlike theme/layout, the stored value can be a custom family name, which
// cannot round-trip through `data-font` (the dataset carries only "custom").
// Storage is therefore the single source of truth and the dataset is a CSS
// hook, with the actual stack applied through the --app-font property.
export type FontRoot = {
  dataset: { font?: string };
  style: { setProperty(name: string, value: string): void };
};
export type FontStorage = {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
};

function apply(root: FontRoot, value: string) {
  root.dataset.font = isFontId(value) ? value : "custom";
  root.style.setProperty("--app-font", fontStackFor(value));
}

export function createFontPreference({
  root,
  storage,
}: {
  root: FontRoot;
  storage: FontStorage;
}) {
  let current: string = DEFAULT_FONT;
  try {
    const stored = storage.getItem(FONT_STORAGE_KEY);
    current = (stored && normalizeFontValue(stored)) || DEFAULT_FONT;
  } catch {
    current = DEFAULT_FONT;
  }
  apply(root, current);

  return {
    get current(): string {
      return current;
    },
    select(next: string) {
      const value = normalizeFontValue(next);
      if (!value) return;
      current = value;
      apply(root, value);
      try {
        storage.setItem(FONT_STORAGE_KEY, value);
      } catch {
        // Font application remains usable when persistence is unavailable.
      }
    },
  };
}
