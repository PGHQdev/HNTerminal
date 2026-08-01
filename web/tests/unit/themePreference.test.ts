import { describe, expect, test } from "bun:test";
import { DEFAULT_THEME, THEMES, THEME_IDS } from "../../src/theme/themes";
import { createThemePreference } from "../../src/theme/themePreference";

type FakeRoot = { dataset: Record<string, string | undefined> };

function fakeStorage(initial: string | null = null) {
  let value = initial;
  return {
    getItem: () => value,
    setItem: (_key: string, next: string) => { value = next; },
    value: () => value,
  };
}

describe("theme registry", () => {
  test("ships eleven stable unique theme ids in the approved groups", () => {
    expect(THEME_IDS).toEqual([
      "akihabara", "kanagawa-wave", "sakura", "matcha", "ronin",
      "ibm-blue", "monokai", "vt100", "amber-crt", "solarized-dark",
      "classic",
    ]);
    expect(new Set(THEME_IDS).size).toBe(11);
    expect(THEMES.filter((theme) => theme.collection === "japan")).toHaveLength(5);
    expect(THEMES.filter((theme) => theme.collection === "classic-terminal")).toHaveLength(5);
    expect(THEMES.filter((theme) => theme.collection === "hacker-news")).toHaveLength(1);
    expect(THEMES.every((theme) => theme.swatches.length === 5)).toBe(true);
    expect(DEFAULT_THEME).toBe("akihabara");
  });
});

describe("theme preference", () => {
  test("adopts and applies a valid stored theme", () => {
    const root: FakeRoot = { dataset: {} };
    const storage = fakeStorage("ibm-blue");
    const preference = createThemePreference({ root, storage });
    expect(preference.current).toBe("ibm-blue");
    expect(root.dataset.theme).toBe("ibm-blue");
  });

  test("falls back when the stored value is invalid", () => {
    const root: FakeRoot = { dataset: {} };
    const preference = createThemePreference({ root, storage: fakeStorage("matrix") });
    expect(preference.current).toBe("akihabara");
    expect(root.dataset.theme).toBe("akihabara");
  });

  test("applies in memory when storage reads and writes throw", () => {
    const root: FakeRoot = { dataset: {} };
    const storage = {
      getItem: () => { throw new Error("blocked"); },
      setItem: () => { throw new Error("blocked"); },
    };
    const preference = createThemePreference({ root, storage });
    expect(preference.current).toBe("akihabara");
    preference.select("classic");
    expect(preference.current).toBe("classic");
    expect(root.dataset.theme).toBe("classic");
  });

  test("persists an explicitly selected theme", () => {
    const root: FakeRoot = { dataset: {} };
    const storage = fakeStorage();
    const preference = createThemePreference({ root, storage });
    preference.select("kanagawa-wave");
    expect(storage.value()).toBe("kanagawa-wave");
  });
});
