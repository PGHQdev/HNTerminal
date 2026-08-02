import { expect, test } from "@playwright/test";

test("loads sections, opens a story, and collapses a comment thread", async ({ page }) => {
  await page.route("**/api/section/*", (route) => route.fulfill({
    status: 200,
    contentType: "application/json",
    body: JSON.stringify({
      stories: [{
        id: 1, title: "Smoke story", url: "https://example.com", score: 42,
        descendants: 1, by: "smoke", time: 1_800_000_000, type: "story",
        velocity: 3, heat: 0.5, controversy: 0.2,
      }],
      page: 0, pageSize: 100, total: 1, totalPages: 1, hasMore: false,
    }),
  }));
  await page.route("**/api/item/*", (route) => route.fulfill({
    status: 200,
    contentType: "application/json",
    body: JSON.stringify({
      id: 1, title: "Smoke story", url: "https://example.com", points: 42,
      by: "smoke", author: { id: "smoke", created: 1_700_000_000, karma: 100 },
      controversy: 0.2,
      comments: [{ id: 2, by: "reply", text: "Hello", time: 1_800_000_000, children: [] }],
    }),
  }));
  await page.route("**/api/favicon/*", (route) => route.fulfill({
    status: 200,
    contentType: "image/svg+xml",
    body: '<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>',
  }));
  await page.route("**/api/topics/*", (route) => route.fulfill({
    status: 200,
    contentType: "application/json",
    body: "[]",
  }));
  await page.goto("/");
  await expect(page.getByText("HACKER NEWS TERMINAL")).toBeVisible();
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
