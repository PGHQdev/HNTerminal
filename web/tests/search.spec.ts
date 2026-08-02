import { expect, test } from "@playwright/test";
import { installCommonRoutes } from "./helpers";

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
