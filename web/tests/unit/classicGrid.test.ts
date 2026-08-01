import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { CLASSIC_GRID_COLUMNS } from "../../src/layout/columns";
import { HEAT_MAX_PX } from "../../src/layout/atoms/HeatMeter";

describe("classic grid contracts", () => {
  test("ships the lean column set without pct ctv by", () => {
    expect([...CLASSIC_GRID_COLUMNS]).toEqual(["#", "title", "pts", "vel", "cmt", "age", "domain"]);
    expect(CLASSIC_GRID_COLUMNS).not.toContain("pct");
    expect(CLASSIC_GRID_COLUMNS).not.toContain("ctv");
    expect(CLASSIC_GRID_COLUMNS).not.toContain("by");
  });

  test("heat max width is 14px", () => {
    expect(HEAT_MAX_PX).toBe(14);
  });

  test("title cell CSS prevents flex-grow orphaning", () => {
    const css = readFileSync(join(import.meta.dir, "../../src/layout/classic-grid.css"), "utf8");
    expect(css).toMatch(/\.title\s*\{[^}]*flex:\s*0 1 auto/s);
    expect(css).not.toMatch(/\.title\s*\{[^}]*flex:\s*1[;\s]/s);
    expect(css).toContain(`var(--w) * ${HEAT_MAX_PX}px`);
    expect(css).toMatch(/grid-template-columns:\s*3ch minmax\(0, 1fr\) 5ch 5ch 5ch 4ch 15ch/);
  });

  test("classic-grid.css defines the zoned rising shell", () => {
    const css = readFileSync(join(import.meta.dir, "../../src/layout/classic-grid.css"), "utf8");
    expect(css).toContain(".classic-grid");
    expect(css).toContain(".rising-rail");
    expect(css).toContain("1100px");
    expect(css).toContain("240px");
  });
});
