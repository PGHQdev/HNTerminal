import { describe, expect, test } from "bun:test";
import {
  selectBreakout,
  selectControversy,
  selectDomainMovers,
  selectUnansweredAsks,
} from "../../src/layout/railSelectors";
import type { Story } from "../../src/layout/types";

let nextId = 1;
function story(over: Partial<Story> = {}): Story {
  return {
    id: nextId++,
    title: over.title ?? `Story ${nextId}`,
    url: over.url ?? "https://example.com/x",
    score: over.score ?? 10,
    descendants: over.descendants ?? 2,
    by: "u",
    time: over.time ?? 1_800_000_000,
    type: "story",
    velocity: 0,
    heat: 0,
    controversy: over.controversy ?? 0,
    percentile: over.percentile,
    ...over,
  } as Story;
}

describe("selectControversy", () => {
  test("orders by comments-per-point, requires engagement floor", () => {
    const low = story({ score: 100, descendants: 45, controversy: 0.45 }); // ratio 0.45 — high volume but consensus
    const flame = story({ score: 30, descendants: 60, controversy: 2.0 });
    const quiet = story({ score: 8, descendants: 4, controversy: 0.5 }); // below the 10-comment floor
    const got = selectControversy([low, flame, quiet]);
    expect(got.map((s) => s.id)).toContain(flame.id);
    expect(got[0]).toEqual(flame);
    expect(got.map((s) => s.id)).not.toContain(quiet.id);
  });

  test("empty list returns empty", () => {
    expect(selectControversy([])).toEqual([]);
  });
});

describe("selectBreakout", () => {
  const now = Date.now() / 1000;
  test("needs p≥95 AND age<6h", () => {
    const hot = story({ percentile: 97, time: now - 3600, score: 400 });
    const old = story({ percentile: 99, time: now - 8 * 3600, score: 900 });
    const mid = story({ percentile: 80, time: now - 600, score: 800 });
    const got = selectBreakout([hot, old, mid]);
    expect(got.map((s) => s.id)).toEqual([hot.id]);
  });

  test("missing percentile never breaks out", () => {
    expect(selectBreakout([story({ time: now - 100 })])).toEqual([]);
  });
});

describe("selectDomainMovers", () => {
  test("counts per domain, ignores singles, sorts desc", () => {
    const rows = [
      story({ url: "https://github.com/a" }),
      story({ url: "https://github.com/b" }),
      story({ url: "https://www.arxiv.org/abs/1" }),
      story({ url: "https://arxiv.org/abs/2" }),
      story({ url: "https://arxiv.org/abs/3" }),
      story({ url: "https://lonely.example/x" }),
      story({ url: "" }), // no url
    ];
    const got = selectDomainMovers(rows);
    expect(got).toEqual([
      { domain: "arxiv.org", count: 3 },
      { domain: "github.com", count: 2 },
    ]);
  });
});

describe("selectUnansweredAsks", () => {
  test("high score + few comments wins; busy threads excluded", () => {
    const needy = story({ score: 40, descendants: 1 });
    const answered = story({ score: 60, descendants: 30 });
    const weak = story({ score: 5, descendants: 0 });
    const got = selectUnansweredAsks([needy, answered, weak]);
    expect(got.map((s) => s.id)).toEqual([needy.id]);
  });
});
