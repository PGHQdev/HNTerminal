import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import {
  SUBMIT_VALIDATION_MESSAGE,
  extractFnid,
  extractFnop,
  submit,
  validateSubmitInput,
} from "../src/hn/submit";

const fixturesDir = join(import.meta.dir, "../fixtures");

function loadFixture(name: string): string {
  return readFileSync(join(fixturesDir, name), "utf8");
}

describe("validateSubmitInput", () => {
  test("accepts title and url", () => {
    expect(validateSubmitInput({ title: "Story", url: "https://example.com" })).toEqual({
      ok: true,
      value: { title: "Story", url: "https://example.com" },
    });
  });

  test("accepts title and text", () => {
    expect(validateSubmitInput({ title: "Ask HN", text: "What do you think?" })).toEqual({
      ok: true,
      value: { title: "Ask HN", text: "What do you think?" },
    });
  });

  test("rejects invalid payloads", () => {
    expect(validateSubmitInput({ title: "", url: "https://example.com" }).ok).toBe(false);
    expect(
      validateSubmitInput({ title: "Story", url: "https://example.com", text: "body" }).ok,
    ).toBe(false);
    expect(validateSubmitInput({ title: "Story" }).ok).toBe(false);
  });
});

describe("extractFnid", () => {
  const html = loadFixture("submit-form.html");

  test("extracts fnid from submit form fixture", () => {
    expect(extractFnid(html)).toBe("FNID123");
  });

  test("returns null when form absent", () => {
    expect(extractFnid("<html></html>")).toBeNull();
  });

  test("returns null when fnid input absent", () => {
    expect(
      extractFnid('<form action="r"><input name="other" value="x"></form>'),
    ).toBeNull();
  });
});

describe("extractFnop", () => {
  const html = loadFixture("submit-form.html");

  test("extracts fnop from submit form fixture", () => {
    expect(extractFnop(html)).toBe("submit-page");
  });
});

describe("submit", () => {
  test("posts link story with fnid, fnop, title, url", async () => {
    const html = loadFixture("submit-form.html");
    const calls: { get: string[]; post: { path: string; body: Record<string, string> }[] } = {
      get: [],
      post: [],
    };

    const result = await submit(
      { title: "My Story", url: "https://example.com" },
      {
        requestId: "req-1",
        get: async (path) => {
          calls.get.push(path);
          if (path === "submit") return html;
          return "<html></html>";
        },
        post: async (path, body) => {
          calls.post.push({ path, body });
        },
      },
    );

    expect(result).toEqual({ v: 1, requestId: "req-1", ok: true });
    expect(result).not.toHaveProperty("fnid");
    expect(JSON.stringify(result)).not.toContain("FNID123");
    expect(calls.get).toEqual(["submit"]);
    expect(calls.post).toEqual([
      {
        path: "r",
        body: {
          fnid: "FNID123",
          fnop: "submit-page",
          title: "My Story",
          url: "https://example.com",
        },
      },
    ]);
  });

  test("posts text story with fnid, fnop, title, text", async () => {
    const html = loadFixture("submit-form.html");
    const calls: { path: string; body: Record<string, string> }[] = [];

    const result = await submit(
      { title: "Ask HN", text: "What do you think?" },
      {
        requestId: "req-2",
        get: async () => html,
        post: async (path, body) => {
          calls.push({ path, body });
        },
      },
    );

    expect(result.ok).toBe(true);
    expect(calls).toEqual([
      {
        path: "r",
        body: {
          fnid: "FNID123",
          fnop: "submit-page",
          title: "Ask HN",
          text: "What do you think?",
        },
      },
    ]);
  });

  test("missing form returns csrf_missing", async () => {
    const result = await submit(
      { title: "Story", url: "https://example.com" },
      {
        requestId: "req-3",
        get: async () => "<html></html>",
        post: async () => undefined,
      },
    );

    expect(result).toEqual({
      v: 1,
      requestId: "req-3",
      ok: false,
      code: "csrf_missing",
    });
  });

  test("invalid payload returns unsupported with message", async () => {
    const result = await submit(
      { title: "Story" },
      {
        requestId: "req-4",
        get: async () => loadFixture("submit-form.html"),
        post: async () => undefined,
      },
    );

    expect(result).toEqual({
      v: 1,
      requestId: "req-4",
      ok: false,
      code: "unsupported",
      message: SUBMIT_VALIDATION_MESSAGE,
    });
  });
});
