import { describe, expect, test } from "bun:test";
import type { HnWriteErrorCode } from "../../src/hnWrite/protocol";
import { createHnWriteClient } from "../../src/hnWrite/client";
import { runWriteAction } from "../../src/hnWrite/actions";
import { statusMessage } from "../../src/hnWrite/statusCopy";
import { hnLoginUrl } from "../../src/hnWrite/deepLinks";

const DEEP_LINK = "https://news.ycombinator.com/item?id=1";

describe("statusMessage", () => {
  const cases: [HnWriteErrorCode, string][] = [
    ["not_logged_in", "Log in on Hacker News to continue"],
    ["forbidden", "HN rejected that action (not allowed or too late)"],
    ["not_found", "Item not found — try refreshing"],
    ["csrf_missing", "Could not complete in-app — opening on HN"],
    ["rate_limited", "Rate limited by HN — wait and try again"],
    ["network", "Network error talking to HN"],
    ["unsupported", "This action is unavailable — opening on HN"],
  ];

  for (const [code, expected] of cases) {
    test(code, () => {
      expect(statusMessage(code)).toBe(expected);
    });
  }

  test("default uses fallback", () => {
    expect(statusMessage(undefined, "custom")).toBe("custom");
  });

  test("default without fallback", () => {
    expect(statusMessage()).toBe("Write action failed");
  });
});

describe("runWriteAction", () => {
  test("absent client → deep_link", async () => {
    const opened: string[] = [];
    const client = createHnWriteClient(null);

    const result = await runWriteAction({
      client,
      op: "upvote",
      payload: { itemId: 1 },
      deepLinkUrl: DEEP_LINK,
      openExternal: (url) => opened.push(url),
    });

    expect(result).toEqual({
      kind: "deep_link",
      url: DEEP_LINK,
      message: "Opening on Hacker News",
    });
    expect(opened).toEqual([DEEP_LINK]);
  });

  test("not_logged_in → login", async () => {
    const opened: string[] = [];
    const client = createHnWriteClient(async () => ({
      v: 1,
      requestId: "r1",
      ok: false,
      code: "not_logged_in",
    }));

    const result = await runWriteAction({
      client,
      op: "upvote",
      payload: { itemId: 1 },
      deepLinkUrl: DEEP_LINK,
      openExternal: (url) => opened.push(url),
    });

    expect(result).toEqual({
      kind: "login",
      url: hnLoginUrl(),
      message: "Log in on Hacker News to continue",
    });
    expect(opened).toEqual([hnLoginUrl()]);
  });

  test("csrf_missing → deep_link", async () => {
    const opened: string[] = [];
    const client = createHnWriteClient(async () => ({
      v: 1,
      requestId: "r1",
      ok: false,
      code: "csrf_missing",
    }));

    const result = await runWriteAction({
      client,
      op: "upvote",
      payload: { itemId: 1 },
      deepLinkUrl: DEEP_LINK,
      openExternal: (url) => opened.push(url),
    });

    expect(result).toEqual({
      kind: "deep_link",
      url: DEEP_LINK,
      message: "Could not complete in-app — opening on HN",
    });
    expect(opened).toEqual([DEEP_LINK]);
  });

  test("ok → lag copy message", async () => {
    const client = createHnWriteClient(async () => ({
      v: 1,
      requestId: "r1",
      ok: true,
      data: { voted: true },
    }));

    const result = await runWriteAction({
      client,
      op: "upvote",
      payload: { itemId: 1 },
      deepLinkUrl: DEEP_LINK,
      openExternal: () => {},
    });

    expect(result).toEqual({
      kind: "ok",
      message: "Done — HN may take ~30s to show the change",
      data: { voted: true },
    });
  });
});
