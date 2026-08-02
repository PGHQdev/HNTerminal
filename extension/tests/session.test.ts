import { describe, expect, test } from "bun:test";
import { parseUsernameFromCookieValue } from "../src/hn/cookieParse";

describe("session cookie parse", () => {
  test("extracts username from user=alice&hash...", () => {
    expect(parseUsernameFromCookieValue("user=alice&hash=abc123")).toBe("alice");
  });

  test("extracts username from alice&hash...", () => {
    expect(parseUsernameFromCookieValue("alice&hash=abc123")).toBe("alice");
  });

  test("returns null when cookie value missing", () => {
    expect(parseUsernameFromCookieValue(null)).toBeNull();
    expect(parseUsernameFromCookieValue(undefined)).toBeNull();
    expect(parseUsernameFromCookieValue("")).toBeNull();
    expect(parseUsernameFromCookieValue("   ")).toBeNull();
  });
});
