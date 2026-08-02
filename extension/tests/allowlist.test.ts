import { describe, expect, test } from "bun:test";
import { isAllowedSender } from "../src/allowlist";

describe("allowlist", () => {
  test("allows local Vite dev origin", () => {
    expect(isAllowedSender("http://localhost:5173")).toBe(true);
  });

  test("denies unknown origins", () => {
    expect(isAllowedSender("https://evil.example")).toBe(false);
  });
});
