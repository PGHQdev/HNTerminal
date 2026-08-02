import { expect, test, type Page } from "@playwright/test";

const ROW_H = 22;

const mk = (start: number, n: number, tags?: (id: number) => string[] | undefined) =>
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
    tags: tags?.(start + i),
  }));

async function stubTopicsAndFavicons(page: Page, topics: { tag: string; count: number }[] = []) {
  await page.route("**/api/topics/*", (route) =>
    route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(topics) }),
  );
  await page.route("**/api/favicon/*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "image/svg+xml",
      body: '<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>',
    }),
  );
}

// Serves `total` stories as pages of 100 and records which pages were asked for.
function stubSectionPages(
  page: Page,
  total: number,
  tags?: (id: number) => string[] | undefined,
): number[] {
  const requested: number[] = [];
  const totalPages = Math.ceil(total / 100);
  void page.route("**/api/section/*", async (route) => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? "0");
    requested.push(pageNumber);
    const start = pageNumber * 100 + 1;
    const count = Math.max(0, Math.min(100, total - pageNumber * 100));
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        stories: mk(start, count, tags),
        page: pageNumber,
        pageSize: 100,
        total,
        totalPages,
        hasMore: pageNumber + 1 < totalPages,
      }),
    });
  });
  return requested;
}

const scrollToRow = (page: Page, row: number) =>
  page.locator(".scroll").evaluate((element, offset) => {
    element.scrollTop = offset;
  }, row * ROW_H);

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
  await stubTopicsAndFavicons(page);

  const pageOneRequest = page.waitForRequest((request) => {
    const url = new URL(request.url());
    return url.pathname.startsWith("/api/section/") && url.searchParams.get("page") === "1";
  });
  await page.goto("/");
  await expect(page.getByRole("link", { name: "Story 1", exact: true })).toBeVisible();
  await pageOneRequest;
  await scrollToRow(page, 100);
  await expect(page.getByRole("link", { name: "Story 101", exact: true })).toBeVisible();
});

test("does not retry a failed prefetched page", async ({ page }) => {
  let pageOneRequests = 0;
  await page.route("**/api/section/*", async (route) => {
    const url = new URL(route.request().url());
    const pageNumber = Number(url.searchParams.get("page") ?? "0");
    if (pageNumber === 1) {
      pageOneRequests++;
      await route.fulfill({ status: 500, contentType: "application/json", body: JSON.stringify({ message: "unavailable" }) });
      return;
    }
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        stories: mk(1, 100),
        page: 0,
        pageSize: 100,
        total: 200,
        totalPages: 2,
        hasMore: true,
      }),
    });
  });
  await stubTopicsAndFavicons(page);

  await page.goto("/");
  await expect(page.getByRole("link", { name: "Story 1", exact: true })).toBeVisible();
  await expect.poll(() => pageOneRequests).toBe(1);
  await page.waitForTimeout(500);
  expect(pageOneRequests).toBe(1);
});

// A mouse reader never moves the keyboard cursor, so scrolling alone has to
// pull the remaining pages — otherwise the list dead-ends around 300 stories.
test("scrolling past the threshold pulls the deeper pages", async ({ page }) => {
  const requested = stubSectionPages(page, 500);
  await stubTopicsAndFavicons(page);

  await page.goto("/");
  await expect(page.getByRole("link", { name: "Story 1", exact: true })).toBeVisible();
  // Pages 1 and 2 warm the window on their own; page 3 sits past the threshold.
  await expect.poll(() => requested).toEqual([0, 1, 2]);
  await page.waitForTimeout(500);
  expect(requested).toEqual([0, 1, 2]);

  await scrollToRow(page, 120);
  await expect.poll(() => requested).toContain(3);
  await scrollToRow(page, 260);
  await expect.poll(() => requested).toContain(4);
  await scrollToRow(page, 400);
  await expect(page.getByRole("link", { name: "Story 401", exact: true })).toBeVisible();
  expect(requested).toEqual([0, 1, 2, 3, 4]);
});

test("stops requesting pages once the last one is loaded", async ({ page }) => {
  const requested = stubSectionPages(page, 150);
  await stubTopicsAndFavicons(page);

  await page.goto("/");
  await expect(page.getByRole("link", { name: "Story 1", exact: true })).toBeVisible();
  await expect.poll(() => requested).toEqual([0, 1]);
  await scrollToRow(page, 150);
  await expect(page.getByRole("link", { name: "Story 150", exact: true })).toBeVisible();
  await page.waitForTimeout(500);
  expect(requested).toEqual([0, 1]);
});

// The cursor indexes filtered rows while the threshold counts accumulated
// stories: a narrow topic used to freeze pagination at three visible rows.
test("a topic filter does not freeze pagination", async ({ page }) => {
  const requested = stubSectionPages(page, 500, (id) => (id <= 3 ? ["ai"] : undefined));
  await stubTopicsAndFavicons(page, [{ tag: "ai", count: 3 }]);

  await page.goto("/");
  await expect.poll(() => requested).toEqual([0, 1, 2]);

  await page.getByRole("button", { name: "ai 3" }).click();
  await expect(page.locator(".row")).toHaveCount(3);
  await expect.poll(() => requested).toEqual([0, 1, 2, 3, 4]);
});
