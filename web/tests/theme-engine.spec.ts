import { expect, test } from "@playwright/test";

const stories = Array.from({ length: 120 }, (_, index) => ({
  id: 5000 - index,
  title: `Theme engine story ${index + 1}`,
  url: `https://example.com/story-${index + 1}`,
  score: 900 - index,
  descendants: 20 + index,
  by: `user${index}`,
  time: 1_800_000_000 - index * 60,
  type: "story",
  velocity: 12,
  heat: 0.8,
  controversy: index === 2 ? 1.2 : 0.2,
}));

test.beforeEach(async ({ page }) => {
  await page.route("**/api/section/*", (route) =>
    route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(stories) }),
  );
  await page.route("**/api/item/*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        id: 5000, title: "Theme engine story 1", url: "https://example.com/story-1",
        points: 900, by: "user0", author: { id: "user0", created: 1_700_000_000, karma: 100 },
        controversy: 0.2,
        comments: [{ id: 6000, by: "reply", text: "Hello", time: 1_800_000_000, children: [] }],
      }),
    }),
  );
});

test("applies a valid saved theme during boot", async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem("hnterminal:theme", "ibm-blue"));
  await page.goto("/");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "ibm-blue");
  await expect(page.locator(".row").first()).toBeVisible();
});

test("falls back to Akihabara for an invalid saved theme", async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem("hnterminal:theme", "matrix"));
  await page.goto("/");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "akihabara");
});

test("still renders when storage access throws", async ({ page }) => {
  await page.addInitScript(() => {
    Storage.prototype.getItem = () => { throw new Error("blocked"); };
    Storage.prototype.setItem = () => { throw new Error("blocked"); };
  });
  await page.goto("/");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "akihabara");
  await expect(page.locator(".row").first()).toBeVisible();
});
