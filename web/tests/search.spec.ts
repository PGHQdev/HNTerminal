import { expect, test } from "@playwright/test";
import { installCommonRoutes } from "./helpers";

async function switchLayout(page: import("@playwright/test").Page, id: "classic-grid" | "split-reader") {
  await page.keyboard.press("/");
  const input = page.locator("input.cmdline-input");
  await input.fill(`layout ${id}`);
  await page.keyboard.press("Enter");
  await page.keyboard.press("Escape");
  await expect(page.locator("html")).toHaveAttribute("data-layout", id);
}

test.beforeEach(async ({ page }) => {
  await installCommonRoutes(page);
});

test("slash focuses cmdline, submit shows hits, open detail, escape restores grid", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator(".grid-cols.row").first()).toBeVisible();

  await page.keyboard.press("/");
  const input = page.locator("input.cmdline-input");
  await expect(input).toBeFocused();
  await input.fill("algo");
  await page.keyboard.press("Enter");

  await expect(page.getByText("Algolia hit story")).toBeVisible();
  await expect(input).not.toBeFocused();

  await page.keyboard.press("a");
  await expect(page.locator(".detail")).toBeVisible();
  await expect(page.locator(".detail")).toContainText("Algolia hit story");

  await page.keyboard.press("Escape");
  await expect(page.locator(".detail")).toHaveCount(0);

  await page.keyboard.press("Escape");
  await expect(page.locator(".grid-cols.row").first()).toBeVisible();
  await expect(page.getByText("Algolia hit story")).toHaveCount(0);
});

test("search overlay takes over the whole view in both layouts", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator(".grid-cols.row").first()).toBeVisible();

  // Classic-grid (the default) — search replaces the grid entirely.
  await page.keyboard.press("/");
  const input = page.locator("input.cmdline-input");
  await input.fill("algo");
  await page.keyboard.press("Enter");
  await expect(page.getByText("Algolia hit story")).toBeVisible();
  await expect(page.locator(".grid-cols.row")).toHaveCount(0);
  await page.keyboard.press("Escape");
  await expect(page.locator(".grid-cols.row").first()).toBeVisible();

  // Split reader — search takes over there too, not just the list pane.
  await switchLayout(page, "split-reader");
  await page.keyboard.press("/");
  await input.fill("algo");
  await page.keyboard.press("Enter");
  await expect(page.getByText("Algolia hit story")).toBeVisible();
  await expect(page.locator(".psr-scroller")).toHaveCount(0);
  await page.keyboard.press("Escape");
  // Exiting search restores the split reader, not the grid.
  await expect(page.locator(".psr-scroller")).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("data-layout", "split-reader");
});

test("search mode is never a trap: focused-Escape, tab click, and status hint", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator(".grid-cols.row").first()).toBeVisible();

  // Enter search and leave focus inside the input (the trap state).
  await page.keyboard.press("/");
  await page.locator("input.cmdline-input").fill("algo");
  await page.keyboard.press("Enter");
  // Re-focus the input to simulate the focused-cmdline state after submission.
  await page.locator("input.cmdline-input").focus();

  // Status line advertises the exit.
  await expect(page.locator(".cmdline-status")).toContainText("esc exits");

  // One Escape from a focused input must leave search mode entirely.
  await page.keyboard.press("Escape");
  await expect(page.locator(".search-results")).toHaveCount(0);
  await expect(page.locator(".grid-cols.row").first()).toBeVisible();

  // Entering search again, then clicking a section tab exits too.
  await page.keyboard.press("/");
  await page.locator("input.cmdline-input").fill("algo");
  await page.keyboard.press("Enter");
  await expect(page.locator(".search-results")).toBeVisible();
  await page.getByRole("tab", { name: "New" }).click();
  await expect(page.locator(".search-results")).toHaveCount(0);
  await expect(page.locator(".grid-cols.row").first()).toBeVisible();
});
