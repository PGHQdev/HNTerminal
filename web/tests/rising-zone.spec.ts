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

test.beforeEach(async ({ page }) => {
  await page.route("**/api/section/*", (route) =>
    route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(stories) }),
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

test("wide viewport shows rising and click selects in the main grid", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await page.goto("/");
  const rail = page.getByRole("complementary", { name: "Rising" });
  await expect(rail).toBeVisible();
  await expect(rail.getByText("Rising story 3", { exact: true })).toBeVisible();
  await rail.getByRole("button", { name: /Rising story 3/ }).click();
  await expect(page.locator(".row[aria-selected='true']")).toContainText("Rising story 3");
});

test("narrow viewport hides rising", async ({ page }) => {
  await page.setViewportSize({ width: 900, height: 800 });
  await page.goto("/");
  await expect(page.locator(".row").first()).toBeVisible();
  await expect(page.getByRole("complementary", { name: "Rising" })).toHaveCount(0);
});
