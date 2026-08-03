import { describe, expect, test } from "bun:test";
import { DEFAULT_LAYOUT, LAYOUT_IDS } from "../../src/layout/layouts";
import {
  LAYOUT_STORAGE_KEY,
  createLayoutPreference,
} from "../../src/layout/layoutPreference";

type FakeRoot = { dataset: Record<string, string | undefined> };

function fakeStorage(initial: string | null = null) {
  let value = initial;
  return {
    getItem: () => value,
    setItem: (_key: string, next: string) => {
      value = next;
    },
    value: () => value,
  };
}

describe("layout registry", () => {
  test("ships the two-layout roster with split-reader default", () => {
    expect(LAYOUT_IDS).toEqual(["classic-grid", "split-reader"]);
    expect(DEFAULT_LAYOUT).toBe("split-reader");
  });
});

describe("layout preference", () => {
  test("adopts and applies a valid stored layout, mirroring data-layout", () => {
    const root: FakeRoot = { dataset: {} };
    const storage = fakeStorage("split-reader");
    const preference = createLayoutPreference({ root, storage });
    expect(preference.current).toBe("split-reader");
    expect(root.dataset.layout).toBe("split-reader");
  });

  test("falls back to the default when the stored value is invalid", () => {
    const root: FakeRoot = { dataset: {} };
    const preference = createLayoutPreference({ root, storage: fakeStorage("bogus") });
    expect(preference.current).toBe(DEFAULT_LAYOUT);
    expect(root.dataset.layout).toBe(DEFAULT_LAYOUT);
  });

  test("persists an explicitly selected layout and updates data-layout", () => {
    const root: FakeRoot = { dataset: {} };
    const storage = fakeStorage();
    const preference = createLayoutPreference({ root, storage });

    preference.select("split-reader");
    expect(storage.value()).toBe("split-reader");
    expect(root.dataset.layout).toBe("split-reader");

    // A fresh preference constructed against the same storage (i.e. a reload)
    // re-reads the persisted choice — the persistence-across-reload contract.
    const reloaded = createLayoutPreference({ root: { dataset: {} }, storage });
    expect(reloaded.current).toBe("split-reader");
  });

  test("writes under the shared storage key", () => {
    const root: FakeRoot = { dataset: {} };
    let captured = "";
    const storage = {
      getItem: () => null,
      setItem: (key: string, next: string) => {
        captured = `${key}=${next}`;
      },
    };
    createLayoutPreference({ root, storage }).select("split-reader");
    expect(captured).toBe(`${LAYOUT_STORAGE_KEY}=split-reader`);
  });

  test("survives storage failures in memory", () => {
    const root: FakeRoot = { dataset: {} };
    const storage = {
      getItem: () => {
        throw new Error("blocked");
      },
      setItem: () => {
        throw new Error("blocked");
      },
    };
    const preference = createLayoutPreference({ root, storage });
    expect(preference.current).toBe(DEFAULT_LAYOUT);
    preference.select("split-reader");
    expect(preference.current).toBe("split-reader");
    expect(root.dataset.layout).toBe("split-reader");
  });
});
