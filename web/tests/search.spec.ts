import { expect, test } from "@playwright/test";

const stories = [
  {
    id: 9001,
    title: "Grid story one",
    url: "https://example.com/a",
    score: 100,
    descendants: 4,
    by: "alice",
    time: 1_800_000_000,
    type: "story",
    velocity: 5,
    heat: 0.5,
    controversy: 0.1,
  },
];

const detail = {
  id: 42,
  title: "Algolia hit story",
  url: "https://example.com",
  points: 10,
  by: "pg",
  author: { id: "pg", created: 1_100_000_000, karma: 1000 },
  comments: [],
  controversy: 0,
};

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
  await page.route("**/api/search*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        hits: [
          {
            id: 42,
            title: "Algolia hit story",
            url: "https://example.com",
            points: 10,
            num_comments: 2,
            created_at_i: 1_800_000_000,
            author: "pg",
          },
        ],
        page: 0,
        nbPages: 1,
      }),
    }),
  );
  await page.route("**/api/item/*", (route) =>
    route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(detail) }),
  );
});

test("slash opens palette, query shows hits, open detail, escape restores grid", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator(".grid-cols.row").first()).toBeVisible();

  await page.keyboard.press("/");
  const input = page.getByLabel("Search Hacker News");
  await expect(input).toBeFocused();
  await input.fill("algo");
  await expect(page.getByText("Algolia hit story")).toBeVisible();

  // Close palette so grid shortcuts apply to search results.
  await page.keyboard.press("Escape");
  await expect(input).toHaveCount(0);

  await page.keyboard.press("a");
  await expect(page.locator(".detail")).toBeVisible();
  await expect(page.locator(".detail")).toContainText("Algolia hit story");

  await page.keyboard.press("Escape");
  await expect(page.locator(".detail")).toHaveCount(0);

  // Clear search: reopen palette, clear query, escape out.
  await page.keyboard.press("/");
  await page.getByLabel("Search Hacker News").fill("");
  await page.keyboard.press("Escape");
  await expect(page.locator(".grid-cols.row").first()).toBeVisible();
  await expect(page.getByText("Algolia hit story")).toHaveCount(0);
});
