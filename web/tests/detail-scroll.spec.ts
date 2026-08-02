import { expect, test } from "@playwright/test";

const longComments = Array.from({ length: 40 }, (_, i) => ({
  id: 100 + i,
  by: `user${i}`,
  text: `<p>Comment body ${i}. ${"word ".repeat(20)}</p>`,
  time: 1_800_000_000 + i,
  children: [],
}));

test.beforeEach(async ({ page }) => {
  await page.route("**/api/section/*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        stories: [{
          id: 1,
          title: "Scrollable detail story",
          url: "https://example.com",
          score: 42,
          descendants: 40,
          by: "smoke",
          time: 1_800_000_000,
          type: "story",
          velocity: 3,
          heat: 0.5,
          controversy: 0.2,
        }],
        page: 0,
        pageSize: 100,
        total: 1,
        totalPages: 1,
        hasMore: false,
      }),
    }),
  );
  await page.route("**/api/item/*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        id: 1,
        title: "Scrollable detail story",
        url: "https://example.com",
        points: 42,
        by: "smoke",
        author: { id: "smoke", created: 1_700_000_000, karma: 100 },
        controversy: 0.2,
        comments: longComments,
      }),
    }),
  );
  await page.route("**/api/favicon/*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "image/svg+xml",
      body: '<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>',
    }),
  );
  await page.route("**/api/topics/*", (route) =>
    route.fulfill({ status: 200, contentType: "application/json", body: "[]" }),
  );
});

test("comment count control is announced as opening comments", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("button", { name: "Open comments (40)" })).toBeVisible();
});

test("Enter opens detail and the panel scrolls its own content", async ({ page }) => {
  await page.setViewportSize({ width: 1100, height: 700 });
  await page.goto("/");
  await expect(page.locator(".row").first()).toBeVisible();

  await page.keyboard.press("Enter");
  const detail = page.locator(".detail");
  await expect(detail).toBeVisible();
  await expect(detail.getByText("Comment body 0.")).toBeVisible();

  const metrics = await detail.evaluate((el) => ({
    clientHeight: el.clientHeight,
    scrollHeight: el.scrollHeight,
    overflowY: getComputedStyle(el).overflowY,
    maxHeight: getComputedStyle(el).maxHeight,
  }));
  expect(metrics.overflowY).toBe("auto");
  expect(metrics.scrollHeight).toBeGreaterThan(metrics.clientHeight);

  await detail.evaluate((el) => {
    el.scrollTop = 1200;
  });
  expect(await detail.evaluate((el) => el.scrollTop)).toBeGreaterThan(500);
  await expect(detail.getByText("Comment body 39.")).toBeVisible();
});

test("double-clicking a row opens comments", async ({ page }) => {
  await page.goto("/");
  await page.locator(".row").first().dblclick();
  await expect(page.locator(".detail")).toBeVisible();
  await expect(page.locator(".detail")).toContainText("Scrollable detail story");
});
