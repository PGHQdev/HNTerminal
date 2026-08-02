import { expect, test } from "@playwright/test";

const mk = (start: number, n: number) =>
  Array.from({ length: n }, (_, i) => ({
    id: start + i,
    title: `Story ${start + i}`,
    url: `https://example.com/${start + i}`,
    score: 10,
    descendants: 1,
    by: "x",
    time: 1_800_000_000,
    type: "story",
    velocity: 0,
    heat: 0.1,
    controversy: 0,
  }));

test("prefetches page 1 after page 0 and appends rows", async ({ page }) => {
  await page.route("**/api/section/*", async (route) => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? "0");
    const stories = pageNumber === 0 ? mk(1, 100) : pageNumber === 1 ? mk(101, 100) : [];
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        stories,
        page: pageNumber,
        pageSize: 100,
        total: 200,
        totalPages: 2,
        hasMore: pageNumber === 0,
      }),
    });
  });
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

  const pageOneRequest = page.waitForRequest((request) => {
    const url = new URL(request.url());
    return url.pathname.startsWith("/api/section/") && url.searchParams.get("page") === "1";
  });
  await page.goto("/");
  await expect(page.getByRole("link", { name: "Story 1", exact: true })).toBeVisible();
  await pageOneRequest;
  await page.locator(".scroll").evaluate((element) => {
    element.scrollTop = 100 * 22;
  });
  await expect(page.getByRole("link", { name: "Story 101", exact: true })).toBeVisible();
});
