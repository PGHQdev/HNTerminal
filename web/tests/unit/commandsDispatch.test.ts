import { describe, expect, test } from "bun:test";
import { parseAndDispatch, helpText } from "../../src/commands/dispatch";
import type { CommandContext } from "../../src/commands/types";

function mockCtx(over: Partial<CommandContext> = {}): CommandContext & {
  calls: { section?: string; search?: string; exit?: boolean; themeOpen?: boolean; themeId?: string; layoutOpen?: boolean; layoutId?: string; fontOpen?: boolean; font?: string };
} {
  const calls: { section?: string; search?: string; exit?: boolean; themeOpen?: boolean; themeId?: string; layoutOpen?: boolean; layoutId?: string; fontOpen?: boolean; font?: string } = {};
  return {
    calls,
    section: "top",
    searchActive: false,
    setSection: (key) => { calls.section = key; },
    enterSearch: (q) => { calls.search = q; },
    exitSearch: () => { calls.exit = true; },
    openThemePicker: () => { calls.themeOpen = true; },
    setThemeById: (id) => { calls.themeId = id; return id === "amber-crt"; },
    openLayoutPicker: () => { calls.layoutOpen = true; },
    setLayoutById: (id) => { calls.layoutId = id; return id === "split-reader"; },
    openFontPicker: () => { calls.fontOpen = true; },
    setFont: (value) => { calls.font = value; return value.trim() ? value.trim() : null; },
    ...over,
  };
}

describe("parseAndDispatch", () => {
  test("empty is noop", () => {
    expect(parseAndDispatch("  ", mockCtx()).kind).toBe("noop");
  });
  test("free text enters search", () => {
    const ctx = mockCtx();
    const r = parseAndDispatch("rust async", ctx);
    expect(ctx.calls.search).toBe("rust async");
    expect(r).toEqual({ kind: "status", message: "search", clearPrompt: true });
  });
  test("search command", () => {
    const ctx = mockCtx();
    parseAndDispatch("search hn wifi", ctx);
    expect(ctx.calls.search).toBe("hn wifi");
  });
  test("section and bare alias", () => {
    const ctx = mockCtx();
    parseAndDispatch("section new", ctx);
    expect(ctx.calls.section).toBe("new");
    const ctx2 = mockCtx();
    parseAndDispatch("jobs", ctx2);
    expect(ctx2.calls.section).toBe("jobs");
  });
  test("section arg is case-insensitive", () => {
    const ctx = mockCtx();
    parseAndDispatch("section NEW", ctx);
    expect(ctx.calls.section).toBe("new");
  });
  test("invalid section arg", () => {
    const ctx = mockCtx();
    const r = parseAndDispatch("section bogus", ctx);
    expect(ctx.calls.section).toBeUndefined();
    expect(r).toEqual({ kind: "status", message: "section: unknown bogus", clearPrompt: false });
  });
  test("theme open and set", () => {
    const ctx = mockCtx();
    expect(parseAndDispatch("theme", ctx)).toMatchObject({ kind: "status", clearPrompt: true });
    expect(ctx.calls.themeOpen).toBe(true);
    const ctx2 = mockCtx();
    const bad = parseAndDispatch("theme nope", ctx2);
    expect(bad).toEqual({ kind: "status", message: "theme: unknown nope", clearPrompt: false });
    const ctx3 = mockCtx();
    parseAndDispatch("theme amber-crt", ctx3);
    expect(ctx3.calls.themeId).toBe("amber-crt");
  });
  test("clear exits search", () => {
    const ctx = mockCtx({ searchActive: true });
    parseAndDispatch("clear", ctx);
    expect(ctx.calls.exit).toBe(true);
  });
  test("stubs", () => {
    expect(parseAndDispatch("filter", mockCtx())).toEqual({
      kind: "status", message: "topic: use the topics row for now", clearPrompt: true,
    });
    expect(parseAndDispatch("rising", mockCtx())).toEqual({
      kind: "status", message: "rising: automatic when wide; toggle later", clearPrompt: true,
    });
  });
  test("layout opens picker and sets by id", () => {
    const ctx = mockCtx();
    expect(parseAndDispatch("layout", ctx)).toEqual({ kind: "status", message: "layout", clearPrompt: true });
    expect(ctx.calls.layoutOpen).toBe(true);
    const ctx2 = mockCtx();
    const bad = parseAndDispatch("layout nope", ctx2);
    expect(bad).toEqual({ kind: "status", message: "layout: unknown nope", clearPrompt: false });
    const ctx3 = mockCtx();
    parseAndDispatch("layout split-reader", ctx3);
    expect(ctx3.calls.layoutId).toBe("split-reader");
  });
  test("font opens picker, sets by id, and accepts custom names", () => {
    const ctx = mockCtx();
    expect(parseAndDispatch("font", ctx)).toEqual({ kind: "status", message: "font", clearPrompt: true });
    expect(ctx.calls.fontOpen).toBe(true);
    const ctx2 = mockCtx();
    parseAndDispatch("font mono", ctx2);
    expect(ctx2.calls.font).toBe("mono");
    const ctx3 = mockCtx();
    const r = parseAndDispatch("font Berkeley Mono", ctx3);
    expect(ctx3.calls.font).toBe("Berkeley Mono");
    expect(r).toEqual({ kind: "status", message: "Berkeley Mono", clearPrompt: true });
  });
  test("help lists commands", () => {
    const r = parseAndDispatch("help", mockCtx());
    expect(r.kind).toBe("status");
    if (r.kind === "status") {
      expect(r.message).toContain("search");
      expect(r.message).toContain("layout");
      expect(helpText()).toContain("/");
    }
  });
  test("registered name wins over search", () => {
    const ctx = mockCtx();
    parseAndDispatch("theme", ctx);
    expect(ctx.calls.search).toBeUndefined();
  });
});
