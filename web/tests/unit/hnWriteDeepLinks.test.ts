import { describe, expect, test } from "bun:test";
import {
  hnDeleteConfirmUrl, hnEditUrl, hnItemUrl, hnLoginUrl, hnReplyUrl, hnSubmitUrl,
} from "../../src/hnWrite/deepLinks";

describe("hn deep links", () => {
  test("canonical paths", () => {
    expect(hnItemUrl(42)).toBe("https://news.ycombinator.com/item?id=42");
    expect(hnReplyUrl(42)).toBe("https://news.ycombinator.com/reply?id=42");
    expect(hnSubmitUrl()).toBe("https://news.ycombinator.com/submit");
    expect(hnEditUrl(42)).toBe("https://news.ycombinator.com/edit?id=42");
    expect(hnDeleteConfirmUrl(42)).toBe("https://news.ycombinator.com/delete-confirm?id=42");
    expect(hnLoginUrl()).toBe("https://news.ycombinator.com/login");
  });
});
