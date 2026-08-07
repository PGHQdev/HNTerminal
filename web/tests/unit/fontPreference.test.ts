import { describe, expect, test } from "bun:test";
import { DEFAULT_FONT, FONT_IDS, FONTS, fontStackFor, normalizeFontValue } from "../../src/font/fonts";
import { createFontPreference } from "../../src/font/fontPreference";

type FakeRoot = {
  dataset: Record<string, string | undefined>;
  style: { setProperty(name: string, value: string): void; props: Record<string, string> };
};

function fakeRoot(): FakeRoot {
  const props: Record<string, string> = {};
  return {
    dataset: {},
    style: {
      props,
      setProperty(name: string, value: string) {
        props[name] = value;
      },
    },
  };
}

function fakeStorage(initial: string | null = null) {
  let value = initial;
  return {
    getItem: () => value,
    setItem: (_key: string, next: string) => { value = next; },
    value: () => value,
  };
}

describe("font registry", () => {
  test("ships the two stack-only fonts with mono as default", () => {
    expect(FONT_IDS).toEqual(["sans", "mono"]);
    expect(DEFAULT_FONT).toBe("mono");
    expect(FONTS.every((font) => font.stack.length > 0)).toBe(true);
  });

  test("normalizes ids, custom names, and garbage", () => {
    expect(normalizeFontValue("mono")).toBe("mono");
    expect(normalizeFontValue("  sans ")).toBe("sans");
    expect(normalizeFontValue("Berkeley Mono")).toBe("Berkeley Mono");
    expect(normalizeFontValue('Iosevka"; background: url(x)')).toBe("Iosevka background urlx");
    expect(normalizeFontValue('"\'{};:')).toBeNull();
    expect(normalizeFontValue("   ")).toBeNull();
  });

  test("custom names resolve to a quoted family over the mono stack", () => {
    expect(fontStackFor("Berkeley Mono")).toStartWith('"Berkeley Mono", ui-monospace');
    expect(fontStackFor("mono")).toStartWith("ui-monospace");
  });
});

describe("font preference", () => {
  test("adopts and applies a valid stored font", () => {
    const root = fakeRoot();
    const preference = createFontPreference({ root, storage: fakeStorage("mono") });
    expect(preference.current).toBe("mono");
    expect(root.dataset.font).toBe("mono");
    expect(root.style.props["--app-font"]).toStartWith("ui-monospace");
  });

  test("adopts a stored custom family name", () => {
    const root = fakeRoot();
    const preference = createFontPreference({ root, storage: fakeStorage("Berkeley Mono") });
    expect(preference.current).toBe("Berkeley Mono");
    expect(root.dataset.font).toBe("custom");
    expect(root.style.props["--app-font"]).toStartWith('"Berkeley Mono"');
  });

  test("falls back when the stored value is empty after normalizing", () => {
    const root = fakeRoot();
    const preference = createFontPreference({ root, storage: fakeStorage('";{}') });
    expect(preference.current).toBe("mono");
    expect(root.dataset.font).toBe("mono");
  });

  test("applies in memory when storage reads and writes throw", () => {
    const root = fakeRoot();
    const storage = {
      getItem: () => { throw new Error("blocked"); },
      setItem: () => { throw new Error("blocked"); },
    };
    const preference = createFontPreference({ root, storage });
    expect(preference.current).toBe("mono");
    preference.select("sans");
    expect(preference.current).toBe("sans");
    expect(root.dataset.font).toBe("sans");
  });

  test("persists an explicitly selected font and ignores empty input", () => {
    const root = fakeRoot();
    const storage = fakeStorage();
    const preference = createFontPreference({ root, storage });
    preference.select("Comic Mono");
    expect(storage.value()).toBe("Comic Mono");
    preference.select("   ");
    expect(preference.current).toBe("Comic Mono");
  });
});
