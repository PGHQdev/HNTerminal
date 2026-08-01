import { describe, expect, test } from "bun:test";
import { RISING_LIMIT, RISING_MIN_COUNT, selectRising } from "../../src/layout/rising";
import type { Story } from "../../src/layout/types";

function story(partial: Partial<Story> & Pick<Story, "id" | "heat" | "score">): Story {
  return {
    title: `Story ${partial.id}`,
    descendants: 0,
    by: "x",
    time: 1_800_000_000,
    type: "story",
    velocity: 0,
    controversy: 0,
    ...partial,
  };
}

describe("selectRising", () => {
  test("exports defaults", () => {
    expect(RISING_LIMIT).toBe(8);
    expect(RISING_MIN_COUNT).toBe(3);
  });

  test("orders by heat desc, then score desc, then earlier list index", () => {
    const rows = [
      story({ id: 1, heat: 0.5, score: 10 }),
      story({ id: 2, heat: 0.9, score: 5 }),
      story({ id: 3, heat: 0.9, score: 50 }),
      story({ id: 4, heat: 0.9, score: 50 }),
      story({ id: 5, heat: 0, score: 100 }),
    ];
    expect(selectRising(rows).map((s) => s.id)).toEqual([3, 4, 2, 1]);
  });

  test("respects limit and minHeat", () => {
    const rows = [
      story({ id: 1, heat: 0.1, score: 1 }),
      story({ id: 2, heat: 0.2, score: 1 }),
      story({ id: 3, heat: 0.3, score: 1 }),
      story({ id: 4, heat: 0.4, score: 1 }),
    ];
    expect(selectRising(rows, { limit: 2 }).map((s) => s.id)).toEqual([4, 3]);
    expect(selectRising(rows, { minHeat: 0.25 }).map((s) => s.id)).toEqual([4, 3]);
  });

  test("returns empty when nothing qualifies", () => {
    expect(selectRising([story({ id: 1, heat: 0, score: 1 })])).toEqual([]);
    expect(selectRising([])).toEqual([]);
  });

  test("default limit caps at RISING_LIMIT when 8+ stories qualify", () => {
    const rows = Array.from({ length: 10 }, (_, i) =>
      story({ id: i + 1, heat: 1 - i * 0.01, score: 1 }),
    );
    expect(selectRising(rows)).toHaveLength(RISING_LIMIT);
  });
});
