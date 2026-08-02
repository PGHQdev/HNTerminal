import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { extractVotePath } from "../src/hn/parse";
import { vote } from "../src/hn/vote";

const fixturesDir = join(import.meta.dir, "../fixtures");

function loadFixture(name: string): string {
  return readFileSync(join(fixturesDir, name), "utf8");
}

describe("extractVotePath", () => {
  const html = loadFixture("item-with-upvote.html");

  test("extracts upvote path from fixture", () => {
    const result = extractVotePath(html, 42, "up");
    expect(result).toEqual({
      ok: true,
      path: "vote?id=42&how=up&auth=TOKEN",
    });
  });

  test("extracts unvote path from fixture", () => {
    const result = extractVotePath(html, 42, "un");
    expect(result).toEqual({
      ok: true,
      path: "vote?id=42&how=un&auth=TOKEN",
    });
  });

  test("returns csrf_missing when link absent", () => {
    expect(extractVotePath("<html></html>", 42, "up")).toEqual({
      ok: false,
      code: "csrf_missing",
    });
  });

  test("returns forbidden when nosee class present", () => {
    const nosee = loadFixture("item-nosee.html");
    expect(extractVotePath(nosee, 42, "up")).toEqual({
      ok: false,
      code: "forbidden",
    });
  });
});

describe("vote", () => {
  test("success returns itemId", async () => {
    const html = loadFixture("item-with-upvote.html");
    const calls: string[] = [];
    const result = await vote(42, "up", {
      requestId: "req-1",
      get: async (path) => {
        calls.push(path);
        if (path === "item?id=42") return html;
        return "";
      },
    });

    expect(result).toEqual({
      v: 1,
      requestId: "req-1",
      ok: true,
      data: { itemId: 42 },
    });
    expect(calls).toEqual([
      "item?id=42",
      "vote?id=42&how=up&auth=TOKEN",
    ]);
  });

  test("nosee returns forbidden", async () => {
    const html = loadFixture("item-nosee.html");
    const result = await vote(42, "up", {
      requestId: "req-2",
      get: async () => html,
    });

    expect(result).toEqual({
      v: 1,
      requestId: "req-2",
      ok: false,
      code: "forbidden",
    });
  });

  test("missing link returns csrf_missing", async () => {
    const result = await vote(42, "up", {
      requestId: "req-3",
      get: async () => "<html></html>",
    });

    expect(result).toEqual({
      v: 1,
      requestId: "req-3",
      ok: false,
      code: "csrf_missing",
    });
  });
});
