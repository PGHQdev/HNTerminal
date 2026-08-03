import { expect, test } from "@playwright/test";
import { installCommonRoutes } from "./helpers";

test.beforeEach(async ({ page }) => {
  await installCommonRoutes(page);
});

test("/ redirects to /top", async ({ page }) => {
  await page.goto("/");
  await expect(page).toHaveURL(/\/top$/);
  await expect(page.getByRole("tab", { name: "Top" })).toHaveAttribute("aria-selected", "true");
  await expect(page).toHaveTitle(/Top/);
});

test("direct section URL selects that tab", async ({ page }) => {
  await page.goto("/ask");
  await expect(page).toHaveURL(/\/ask$/);
  await expect(page.getByRole("tab", { name: "Ask" })).toHaveAttribute("aria-selected", "true");
  await expect(page).toHaveTitle(/Ask/);
  await expect(page.locator(".grid-cols.row").first()).toBeVisible();
});

test("tab click pushes section path", async ({ page }) => {
  await page.goto("/top");
  await page.getByRole("tab", { name: "Show" }).click();
  await expect(page).toHaveURL(/\/show$/);
  await expect(page.getByRole("tab", { name: "Show" })).toHaveAttribute("aria-selected", "true");
});

test("browser back restores previous section", async ({ page }) => {
  await page.goto("/top");
  await page.getByRole("tab", { name: "New" }).click();
  await expect(page).toHaveURL(/\/new$/);
  await page.goBack();
  await expect(page).toHaveURL(/\/top$/);
  await expect(page.getByRole("tab", { name: "Top" })).toHaveAttribute("aria-selected", "true");
});

test("unknown path soft-falls back to /top", async ({ page }) => {
  await page.goto("/not-a-section");
  await expect(page).toHaveURL(/\/top$/);
  await expect(page.getByRole("tab", { name: "Top" })).toHaveAttribute("aria-selected", "true");
});
