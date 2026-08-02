import { describe, expect, test } from "bun:test";
import {
  SUBMIT_VALIDATION_MESSAGE,
  validateSubmit,
} from "../../src/hnWrite/submitValidation";

describe("validateSubmit", () => {
  test("accepts title and url", () => {
    expect(validateSubmit({ title: "Story", url: "https://example.com" })).toEqual({
      ok: true,
      value: { title: "Story", url: "https://example.com" },
    });
  });

  test("accepts title and text", () => {
    expect(validateSubmit({ title: "Ask HN", text: "What do you think?" })).toEqual({
      ok: true,
      value: { title: "Ask HN", text: "What do you think?" },
    });
  });

  test("trims fields", () => {
    expect(validateSubmit({ title: "  Story  ", url: "  https://example.com  " })).toEqual({
      ok: true,
      value: { title: "Story", url: "https://example.com" },
    });
  });

  test("rejects missing title", () => {
    const result = validateSubmit({ title: "  ", url: "https://example.com" });
    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.message).toBe(SUBMIT_VALIDATION_MESSAGE);
  });

  test("rejects both url and text", () => {
    const result = validateSubmit({
      title: "Story",
      url: "https://example.com",
      text: "body",
    });
    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.message).toBe(SUBMIT_VALIDATION_MESSAGE);
  });

  test("rejects neither url nor text", () => {
    const result = validateSubmit({ title: "Story" });
    expect(result.ok).toBe(false);
    if (!result.ok) expect(result.message).toBe(SUBMIT_VALIDATION_MESSAGE);
  });
});
