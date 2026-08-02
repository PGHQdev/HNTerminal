import { describe, expect, test } from "bun:test";
import {
  REPLY_VALIDATION_MESSAGE,
  validateReply,
} from "../../src/hnWrite/replyValidation";

describe("validateReply", () => {
  test("accepts non-empty text", () => {
    expect(validateReply("hello")).toEqual({
      ok: true,
      value: { text: "hello" },
    });
  });

  test("trims text", () => {
    expect(validateReply("  hello  ")).toEqual({
      ok: true,
      value: { text: "hello" },
    });
  });

  test("rejects empty text", () => {
    const result = validateReply("");
    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.message).toBe(REPLY_VALIDATION_MESSAGE);
  });

  test("rejects whitespace-only text", () => {
    const result = validateReply("   ");
    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.message).toBe(REPLY_VALIDATION_MESSAGE);
  });
});
