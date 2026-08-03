import { describe, expect, test } from "bun:test";
import {
  DEFAULT_SECTION,
  isSectionKey,
  sectionFromPath,
  sectionPath,
} from "../../src/section/sections";

describe("sections", () => {
  test("isSectionKey", () => {
    expect(isSectionKey("top")).toBe(true);
    expect(isSectionKey("ask")).toBe(true);
    expect(isSectionKey("bogus")).toBe(false);
    expect(isSectionKey("")).toBe(false);
    expect(isSectionKey(undefined)).toBe(false);
  });

  test("sectionPath", () => {
    expect(sectionPath("show")).toBe("/show");
  });

  test("sectionFromPath", () => {
    expect(sectionFromPath("/")).toBe(DEFAULT_SECTION);
    expect(sectionFromPath("/ask")).toBe("ask");
    expect(sectionFromPath("/ask/")).toBe("ask");
    expect(sectionFromPath("/foo")).toBe(DEFAULT_SECTION);
    expect(sectionFromPath("/jobs/extra")).toBe("jobs");
  });
});
