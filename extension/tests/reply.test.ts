import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { extractCommentHmac, reply } from "../src/hn/reply";

const fixturesDir = join(import.meta.dir, "../fixtures");

function loadFixture(name: string): string {
  return readFileSync(join(fixturesDir, name), "utf8");
}

describe("extractCommentHmac", () => {
  const html = loadFixture("item-comment-form.html");

  test("extracts hmac from comment form fixture", () => {
    expect(extractCommentHmac(html)).toBe("HMAC123");
  });

  test("returns null when form absent", () => {
    expect(extractCommentHmac("<html></html>")).toBeNull();
  });

  test("returns null when hmac input absent", () => {
    expect(
      extractCommentHmac('<form action="comment"><input name="other" value="x"></form>'),
    ).toBeNull();
  });
});

describe("reply", () => {
  test("posts comment with parent, hmac, text, goto", async () => {
    const html = loadFixture("item-comment-form.html");
    const calls: { get: string[]; post: { path: string; body: Record<string, string> }[] } = {
      get: [],
      post: [],
    };

    const result = await reply(42, "hello world", {
      requestId: "req-1",
      get: async (path) => {
        calls.get.push(path);
        if (path === "item?id=42") return html;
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
      data: { parentId: 42 },
    });
    expect(calls.get).toEqual(["item?id=42"]);
    expect(calls.post).toEqual([
      {
        path: "comment",
        body: {
          parent: "42",
          hmac: "HMAC123",
          text: "hello world",
          goto: "item?id=42",
        },
      },
    ]);
  });

  test("falls back to reply page when item has no form", async () => {
    const html = loadFixture("item-comment-form.html");
    const calls: string[] = [];

    await reply(99, "nested", {
      requestId: "req-2",
      get: async (path) => {
        calls.push(path);
        if (path === "reply?id=99") return html;
        return "<html></html>";
      },
      post: async () => undefined,
    });

    expect(calls).toEqual(["item?id=99", "reply?id=99"]);
  });

  test("missing form returns csrf_missing", async () => {
    const result = await reply(42, "text", {
      requestId: "req-3",
      get: async () => "<html></html>",
      post: async () => undefined,
    });

    expect(result).toEqual({
      v: 1,
      requestId: "req-3",
      ok: false,
      code: "csrf_missing",
    });
  });
});
