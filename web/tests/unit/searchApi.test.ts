import { describe, expect, test } from "bun:test";
import { shouldFetchSearchQuery } from "../../src/search/api";

describe("shouldFetchSearchQuery", () => {
  test("requires two non-space characters", () => {
    expect(shouldFetchSearchQuery("")).toBe(false);
    expect(shouldFetchSearchQuery(" a ")).toBe(false);
    expect(shouldFetchSearchQuery("hn")).toBe(true);
  });
});
