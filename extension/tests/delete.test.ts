import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import {
  deleteComment,
  extractDeleteFnid,
  extractDeleteFnop,
} from "../src/hn/delete";

const fixturesDir = join(import.meta.dir, "../fixtures");

function loadFixture(name: string): string {
  return readFileSync(join(fixturesDir, name), "utf8");
}

describe("extractDeleteFnid", () => {
  const html = loadFixture("delete-confirm.html");

  test("extracts fnid from delete confirm fixture", () => {
    expect(extractDeleteFnid(html)).toBe("DELETEFNID789");
  });

  test("returns null when form absent", () => {
    expect(extractDeleteFnid("<html></html>")).toBeNull();
  });

  test("returns null when fnid input absent", () => {
    expect(
      extractDeleteFnid('<form action="x"><input name="other" value="x"></form>'),
    ).toBeNull();
  });
});

describe("extractDeleteFnop", () => {
  const html = loadFixture("delete-confirm.html");

  test("extracts fnop from delete confirm fixture", () => {
    expect(extractDeleteFnop(html)).toBe("delete-page");
  });
});

describe("deleteComment", () => {
  test("posts delete with fnid and fnop", async () => {
    const html = loadFixture("delete-confirm.html");
    const calls: { get: string[]; post: { path: string; body: Record<string, string> }[] } = {
      get: [],
      post: [],
    };

    const result = await deleteComment(42, {
      requestId: "req-1",
      get: async (path) => {
        calls.get.push(path);
        if (path === "delete-confirm?id=42") return html;
        return "<html></html>";
      },
      post: async (path, body) => {
        calls.post.push({ path, body });
      },
    });

    expect(result).toEqual({
      v: 1,
      requestId: "req-1",
      ok: true,
      data: { itemId: 42 },
    });
    expect(result).not.toHaveProperty("fnid");
    expect(JSON.stringify(result)).not.toContain("DELETEFNID789");
    expect(calls.get).toEqual(["delete-confirm?id=42"]);
    expect(calls.post).toEqual([
      {
        path: "x",
        body: {
          fnid: "DELETEFNID789",
          fnop: "delete-page",
        },
      },
    ]);
  });

  test("missing confirm returns forbidden", async () => {
    const result = await deleteComment(42, {
      requestId: "req-2",
      get: async () => "<html></html>",
      post: async () => undefined,
    });

    expect(result).toEqual({
      v: 1,
      requestId: "req-2",
      ok: false,
      code: "forbidden",
    });
  });
});
