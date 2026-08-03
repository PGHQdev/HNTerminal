import { expect, test } from "@playwright/test";

const stories = Array.from({ length: 6 }, (_, index) => ({
  id: 8000 - index,
  title: `Rising story ${index + 1}`,
  url: `https://example.com/${index + 1}`,
  score: 100 - index * 10,
  descendants: 5,
  by: `user${index}`,
  time: 1_800_000_000,
  type: "story",
  velocity: 10 - index,
  heat: 1 - index * 0.1,
  controversy: 0.1,
}));

// Only the first two stories have heat > 0; the rest are flat (heat 0), so
// only 2 qualify for Rising — below RISING_MIN_COUNT (3).
const belowMinCount = Array.from({ length: 5 }, (_, index) => ({
  id: 8100 - index,
  title: `Flat story ${index + 1}`,
  url: `https://example.com/flat/${index + 1}`,
  score: 50 - index * 5,
  descendants: 2,
  by: `user${index}`,
  time: 1_800_000_000,
  type: "story",
  velocity: 5 - index,
  heat: index < 2 ? 0.5 - index * 0.1 : 0,
  controversy: 0.1,
}));

test.beforeEach(async ({ page }) => {
  await page.route("**/api/section/*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ stories, page: 0, pageSize: 100, total: stories.length, totalPages: 1, hasMore: false }),
    }),
  );
  await page.route("**/api/topics/*", (route) =>
    route.fulfill({ status: 200, contentType: "application/json", body: "[]" }),
  );
  await page.route("**/api/favicon/*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "image/svg+xml",
      body: '<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>',
    }),
  );
});

test("wide viewport shows the signal rail and click selects in the main grid", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await page.goto("/");
  const rail = page.getByRole("complementary", { name: "Signals" });
  await expect(rail).toBeVisible();
  await expect(rail.getByText("Rising story 3", { exact: true })).toBeVisible();
  await rail.getByRole("button", { name: /Rising story 3/ }).click();
  await expect(page.locator(".row[aria-selected='true']")).toContainText("Rising story 3");
});

test("narrow viewport hides the rail", async ({ page }) => {
  await page.setViewportSize({ width: 900, height: 800 });
  await page.goto("/");
  await expect(page.locator(".row").first()).toBeVisible();
  await expect(page.getByRole("complementary", { name: "Signals" })).toHaveCount(0);
});

test("rail stays up when few stories qualify for rising — other sections and actions remain", async ({ page }) => {
  await page.route("**/api/section/*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        stories: belowMinCount,
        page: 0,
        pageSize: 100,
        total: belowMinCount.length,
        totalPages: 1,
        hasMore: false,
      }),
    }),
  );
  await page.setViewportSize({ width: 1280, height: 800 });
  await page.goto("/");
  await expect(page.locator(".row").first()).toBeVisible();
  const rail = page.getByRole("complementary", { name: "Signals" });
  await expect(rail).toBeVisible();
  // The rising section hides below its threshold, but the rail itself stays.
  await expect(rail.locator(".rising-heading", { hasText: "rising" })).toHaveCount(0);
  await expect(rail.getByRole("button", { name: "Request a feature" })).toBeVisible();
  await expect(rail.getByRole("button", { name: "Support me" })).toHaveCount(0);
});

test("keyboard navigation keeps the rail selection in sync with the main grid", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await page.goto("/");
  const rail = page.getByRole("complementary", { name: "Signals" });
  await expect(rail).toBeVisible();
  await expect(rail.locator(".rising-item.selected")).toContainText("Rising story 1");

  await page.keyboard.press("j");
  await page.keyboard.press("j");

  await expect(page.locator(".row[aria-selected='true']")).toContainText("Rising story 3");
  await expect(rail.locator(".rising-item.selected")).toContainText("Rising story 3");
  await expect(rail.locator(".rising-item.selected")).toHaveCount(1);
});
