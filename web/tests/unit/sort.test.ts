import { describe, expect, it } from "bun:test";
import { nextSort, sortStories, type SortState } from "../../src/layout/sort";

const S = (over: Partial<Parameters<typeof sortStories>[0][number]>) => ({
  id: 0, title: "t", score: 0, descendants: 0, by: "x", time: 1_800_000_000,
  type: "story", velocity: 0, heat: 0, controversy: 0, ...over,
});

describe("nextSort", () => {
  it("first click uses the column's natural direction", () => {
    expect(nextSort(null, "score")).toEqual({ key: "score", dir: "desc" });
    expect(nextSort(null, "title")).toEqual({ key: "title", dir: "asc" });
  });
  it("second click on the same column reverses", () => {
    expect(nextSort({ key: "score", dir: "desc" }, "score")).toEqual({ key: "score", dir: "asc" });
    expect(nextSort({ key: "title", dir: "asc" }, "title")).toEqual({ key: "title", dir: "desc" });
  });
  it("switching columns restarts at the natural direction", () => {
    expect(nextSort({ key: "score", dir: "asc" }, "title")).toEqual({ key: "title", dir: "asc" });
  });
});

describe("sortStories", () => {
  const rows = [
    S({ id: 1, title: "Bravo", score: 5, time: 300 }),
    S({ id: 2, title: "alpha", score: 50, time: 100 }),
    S({ id: 3, title: "Charlie", score: 50, time: 200 }),
  ];

  it("null sort returns feed order unchanged", () => {
    expect(sortStories(rows, null).map((r) => r.id)).toEqual([1, 2, 3]);
  });
  it("sorts numbers both directions", () => {
    expect(sortStories(rows, { key: "score", dir: "desc" }).map((r) => r.score)).toEqual([50, 50, 5]);
    expect(sortStories(rows, { key: "score", dir: "asc" }).map((r) => r.score)).toEqual([5, 50, 50]);
  });
  it("keeps equal rows in feed order (stable)", () => {
    expect(sortStories(rows, { key: "score", dir: "desc" }).map((r) => r.id)).toEqual([2, 3, 1]);
  });
  it("sorts titles case-insensitively", () => {
    expect(sortStories(rows, { key: "title", dir: "asc" }).map((r) => r.title)).toEqual(["alpha", "Bravo", "Charlie"]);
  });
  it("age ascending means oldest first", () => {
    expect(sortStories(rows, { key: "age", dir: "asc" }).map((r) => r.time)).toEqual([100, 200, 300]);
    expect(sortStories(rows, { key: "age", dir: "desc" }).map((r) => r.time)).toEqual([300, 200, 100]);
  });
  it("does not mutate the input array", () => {
    const before = rows.map((r) => r.id);
    sortStories(rows, { key: "score", dir: "asc" });
    expect(rows.map((r) => r.id)).toEqual(before);
    const _unused: SortState = null;
    void _unused;
  });
});
