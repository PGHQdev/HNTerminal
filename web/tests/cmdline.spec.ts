import { expect, test } from "@playwright/test";
import { installCommonRoutes } from "./helpers";

test.beforeEach(async ({ page }) => {
  await installCommonRoutes(page);
  await page.goto("/");
  await expect(page.locator(".grid-cols.row").first()).toBeVisible();
});

test("slash focuses cmdline input", async ({ page }) => {
  const input = page.locator("input.cmdline-input");
  await page.keyboard.press("/");
  await expect(input).toBeFocused();
});

test("layout command opens the layout picker", async ({ page }) => {
  const input = page.locator("input.cmdline-input");
  await page.keyboard.press("/");
  await input.fill("layout");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("heading", { name: "Choose layout" })).toBeVisible();
});

test("new command selects New tab", async ({ page }) => {
  const input = page.locator("input.cmdline-input");
  await page.keyboard.press("/");
  await input.fill("new");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("tab", { name: "New" })).toHaveAttribute("aria-selected", "true");
});

test("section new command selects New tab", async ({ page }) => {
  const input = page.locator("input.cmdline-input");
  await page.keyboard.press("/");
  await input.fill("section new");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("tab", { name: "New" })).toHaveAttribute("aria-selected", "true");
});

test("question mark shows full help text", async ({ page }) => {
  await page.keyboard.press("/");
  await page.keyboard.press("?");
  const status = page.locator(".cmdline-status");
  await expect(status).toContainText("search");
  await expect(status).toContainText("open picker or set layout");
  await expect(status).toContainText("(stub) rising toggle");
});

test("help command shows full help text", async ({ page }) => {
  const input = page.locator("input.cmdline-input");
  await page.keyboard.press("/");
  await input.fill("help");
  await page.keyboard.press("Enter");
  const status = page.locator(".cmdline-status");
  await expect(status).toContainText("search");
  await expect(status).toContainText("open picker or set layout");
  await expect(status).toContainText("(stub) rising toggle");
});
