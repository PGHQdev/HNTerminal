import type { Page } from "@playwright/test";

export const gridStories = [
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

export const searchDetail = {
  id: 42,
  title: "Algolia hit story",
  url: "https://example.com",
  points: 10,
  by: "pg",
  author: { id: "pg", created: 1_100_000_000, karma: 1000 },
  comments: [],
  controversy: 0,
};

export async function installCommonRoutes(page: Page) {
  await page.route("**/api/section/*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        stories: gridStories,
        page: 0,
        pageSize: 100,
        total: gridStories.length,
        totalPages: 1,
        hasMore: false,
      }),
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
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify(searchDetail),
    }),
  );
}
