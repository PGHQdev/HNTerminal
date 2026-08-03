// Production smoke: runs against the deployed origin with REAL data.
// Rules for this file: no page.route mocks (the production service worker
// bypasses them), no fixture text ("Story 1" et al.), assertions on behavior
// and structure only. Fixture-driven suites belong to the local suite; the
// deploy's smoke.sh runs ONLY this file. See docs/DEPLOYMENT_RUNBOOK.md.
import { expect, test } from "@playwright/test";

test("home renders real stories", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByText("HACKER NEWS TERMINAL")).toBeVisible();
  await expect(page.locator(".psr-row").first()).toBeVisible({ timeout: 30_000 });
});

test("layout switcher works against live data", async ({ page }) => {
  test.setTimeout(60_000);
  // Fresh profile: split-reader is the default layout.
  await page.goto("/");
  await expect(page.locator("html")).toHaveAttribute("data-layout", "split-reader");
  await expect(page.locator(".psr-row").first()).toBeVisible({ timeout: 30_000 });
  // The debounced live-follow fetch of the cursor story fills the pane with a
  // real thread (anything but the idle hint is data).
  await expect(page.locator(".psr-scroller")).not.toContainText(
    "Move the cursor — the thread follows.",
    { timeout: 30_000 },
  );

  // L opens the picker with both layouts.
  await page.keyboard.press("L");
  await expect(page.getByRole("dialog")).toBeVisible();
  await expect(page.getByRole("radio", { name: /Classic Grid/ })).toBeVisible();
  await expect(page.getByRole("radio", { name: /Split Reader/ })).toBeVisible();

  // Select Classic Grid: attribute flips, grid mounts.
  await page.getByRole("radio", { name: /Classic Grid/ }).click();
  await expect(page.locator("html")).toHaveAttribute("data-layout", "classic-grid");
  await expect(page.locator(".row").first()).toBeVisible();

  // :layout returns to the split reader.
  await page.keyboard.press(":");
  await page.keyboard.type("layout split-reader");
  await page.keyboard.press("Enter");
  await expect(page.locator("html")).toHaveAttribute("data-layout", "split-reader");
  await expect(page.locator(".psr-scroller")).toBeVisible();
});

test("console field accepts commands", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator(".psr-row").first()).toBeVisible({ timeout: 30_000 });
  await page.keyboard.press(":");
  await expect(page.locator(".cmdline-input")).toBeFocused();
  await page.keyboard.type("layout bogus");
  await page.keyboard.press("Enter");
  await expect(page.locator(".cmdline-status")).toContainText("layout: unknown bogus");
});
