import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";

describe("themed scrollbar chrome", () => {
  const css = readFileSync(join(import.meta.dir, "../../src/app.css"), "utf8");

  test("defines WebKit scrollbar track and thumb with theme tokens", () => {
    expect(css).toContain("::-webkit-scrollbar");
    expect(css).toContain("::-webkit-scrollbar-track");
    expect(css).toContain("::-webkit-scrollbar-thumb");
    expect(css).toMatch(/::-webkit-scrollbar\s*\{[^}]*width:\s*10px/s);
    expect(css).toMatch(/::-webkit-scrollbar-track\s*\{[^}]*background:\s*var\(--theme-bg\)/s);
    expect(css).toMatch(/::-webkit-scrollbar-track\s*\{[^}]*border[^}]*var\(--theme-rule\)/s);
    expect(css).toMatch(/::-webkit-scrollbar-thumb\s*\{[^}]*background:\s*var\(--theme-muted\)/s);
    expect(css).toMatch(/::-webkit-scrollbar-thumb\s*\{[^}]*border-radius:\s*0/s);
    expect(css).toMatch(
      /::-webkit-scrollbar-thumb:(?:hover|active)\s*\{[^}]*background:\s*var\(--theme-fg\)/s,
    );
  });

  test("defines Firefox scrollbar color and thin width", () => {
    expect(css).toMatch(/scrollbar-width:\s*thin/);
    expect(css).toMatch(
      /scrollbar-color:\s*var\(--theme-muted\)\s+var\(--theme-bg\)/,
    );
  });
});
