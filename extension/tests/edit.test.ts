import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { editComment, extractEditFnid, extractEditFnop } from "../src/hn/edit";

const fixturesDir = join(import.meta.dir, "../fixtures");

function loadFixture(name: string): string {
  return readFileSync(join(fixturesDir, name), "utf8");
}

describe("extractEditFnid", () => {
  const html = loadFixture("edit-form.html");

  test("extracts fnid from edit form fixture", () => {
    expect(extractEditFnid(html)).toBe("EDITFNID456");
  });

  test("returns null when form absent", () => {
    expect(extractEditFnid("<html></html>")).toBeNull();
  });

  test("returns null when fnid input absent", () => {
    expect(
      extractEditFnid('<form action="x"><input name="other" value="x"></form>'),
    ).toBeNull();
  });
});

describe("extractEditFnop", () => {
  const html = loadFixture("edit-form.html");

  test("extracts fnop from edit form fixture", () => {
    expect(extractEditFnop(html)).toBe("edit-page");
  });
});

describe("editComment", () => {
  test("posts edit with fnid, fnop, text", async () => {
    const html = loadFixture("edit-form.html");
    const calls: { get: string[]; post: { path: string; body: Record<string, string> }[] } = {
      get: [],
      post: [],
    };

    const result = await editComment(42, "updated text", {
      requestId: "req-1",
      get: async (path) => {
        calls.get.push(path);
        if (path === "edit?id=42") return html;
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
    expect(JSON.stringify(result)).not.toContain("EDITFNID456");
    expect(calls.get).toEqual(["edit?id=42"]);
    expect(calls.post).toEqual([
      {
        path: "x",
        body: {
          fnid: "EDITFNID456",
          fnop: "edit-page",
          text: "updated text",
        },
      },
    ]);
  });

  test("missing form returns forbidden", async () => {
    const result = await editComment(42, "text", {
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
