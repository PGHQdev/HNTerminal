import { describe, expect, test } from "bun:test";
import {
  OPENED_ITEMS_CAP,
  OPENED_ITEMS_KEY,
  itemApiPaths,
  readOpenedItems,
  rememberOpenedItem,
} from "../../src/pwa/openedItems";

function mem(initial: Record<string, string> = {}) {
  const store = { ...initial };
  return {
    getItem: (k: string) => (k in store ? store[k] : null),
    setItem: (k: string, v: string) => {
      store[k] = v;
    },
    store,
  };
}

describe("opened items LRU", () => {
  test("remembers MRU order and dedupes", () => {
    const s = mem();
    rememberOpenedItem(s, 1);
    rememberOpenedItem(s, 2);
    rememberOpenedItem(s, 1);
    expect(readOpenedItems(s)).toEqual([1, 2]);
  });

  test("caps at OPENED_ITEMS_CAP", () => {
    const s = mem();
    for (let i = 1; i <= OPENED_ITEMS_CAP + 5; i++) rememberOpenedItem(s, i);
    const ids = readOpenedItems(s);
    expect(ids).toHaveLength(OPENED_ITEMS_CAP);
    expect(ids[0]).toBe(OPENED_ITEMS_CAP + 5);
    expect(ids.at(-1)).toBe(6);
  });

  test("itemApiPaths maps ids", () => {
    expect(itemApiPaths([9, 8])).toEqual(["/api/item/9", "/api/item/8"]);
  });

  test("tolerates corrupt storage", () => {
    const s = mem({ [OPENED_ITEMS_KEY]: "not-json" });
    expect(readOpenedItems(s)).toEqual([]);
  });
});
