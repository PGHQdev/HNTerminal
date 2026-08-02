import { describe, expect, test } from "bun:test";
import { sectionPagePath } from "../../src/pwa/prefetch";

describe("prefetch paths", () => {
  test("sectionPagePath", () => {
    expect(sectionPagePath("top", 0)).toBe("/api/section/top?page=0");
    expect(sectionPagePath("ask", 2)).toBe("/api/section/ask?page=2");
  });
});
