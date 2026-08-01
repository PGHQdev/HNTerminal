import { expect, test } from "@playwright/test";

test("loads sections, opens a story, and collapses a comment thread", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByText("HNTerminal")).toBeVisible();
  await expect(page.locator(".row").first()).toBeVisible({ timeout: 30_000 });

  await page.getByRole("tab", { name: "Ask" }).click();
  await expect(page.locator(".row").first()).toBeVisible({ timeout: 30_000 });
  await page.getByRole("tab", { name: "Jobs" }).click();
  await expect(page.locator(".row").first()).toBeVisible({ timeout: 30_000 });

  await page.locator(".cmt").first().click();
  await expect(page.locator(".detail")).toBeVisible({ timeout: 30_000 });
  const toggle = page.locator(".toggle").first();
  if (await toggle.count()) {
    await toggle.click();
    await expect(toggle).toHaveAttribute("aria-expanded", "false");
  }
});
test("production edge exposes security headers when configured", async ({ request }) => {
  test.skip(!process.env.HTTPS_SMOKE_URL, "set HTTPS_SMOKE_URL for the production-like edge check");
  const response = await request.get(process.env.HTTPS_SMOKE_URL!);
  expect(response.ok()).toBeTruthy();
  expect(response.headers()["x-content-type-options"]).toBe("nosniff");
  expect(response.headers()["x-frame-options"]).toBe("DENY");
});
