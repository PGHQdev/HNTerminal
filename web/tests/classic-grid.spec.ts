import { expect, test } from "@playwright/test";

const stories = [
  {
    id: 9001,
    title: "Short tagged headline",
    url: "https://example.com/a",
    score: 900,
    descendants: 12,
    by: "alice",
    time: 1_800_000_000,
    type: "story",
    velocity: 20,
    heat: 0.9,
    controversy: 0.2,
    tags: ["security"],
  },
  {
    id: 9000,
    title: "Another story without tags",
    url: "https://example.com/b",
    score: 10,
    descendants: 1,
    by: "bob",
    time: 1_800_000_000,
    type: "story",
    velocity: 0,
    heat: 0.1,
    controversy: 0.1,
  },
];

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

test("classic grid uses the lean column set", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator(".row").first()).toBeVisible();
  const headers = await page.locator(".grid-cols.head button").allTextContents();
  expect(headers.map((h) => h.trim().toLowerCase())).toEqual([
    "#",
    "title",
    "pts",
    "vel",
    "cmt",
    "age",
    "domain",
  ]);
  expect(headers.join(" ")).not.toMatch(/pct|ctv|\bby\b/i);
});

test("tags stay adjacent to the title text", async ({ page }) => {
  await page.goto("/");
  const gap = await page.locator(".row").first().evaluate((row) => {
    const title = row.querySelector(".title");
    const tag = row.querySelector(".tag");
    if (!title || !tag) return -1;
    const range = document.createRange();
    range.selectNodeContents(title);
    const rects = range.getClientRects();
    const textRight = rects.length ? rects[rects.length - 1].right : title.getBoundingClientRect().left;
    return Math.round(tag.getBoundingClientRect().left - textRight);
  });
  expect(gap).toBeGreaterThanOrEqual(0);
  expect(gap).toBeLessThan(40);
});

test("high-score heat gutter exceeds the old 6px cap and stays within 14px", async ({ page }) => {
  await page.goto("/");
  await page.evaluate(() => {
    document.documentElement.dataset.theme = "akihabara";
  });
  const width = await page.locator(".row").first().evaluate((row) =>
    Number.parseFloat(getComputedStyle(row, "::before").width),
  );
  expect(width).toBeGreaterThan(6);
  expect(width).toBeLessThanOrEqual(14);
});

test("column headers sort both directions, selection follows the story, # resets", async ({ page }) => {
  await page.goto("/");
  const firstTitle = () => page.locator(".grid-cols.row").first().locator(".title").innerText();

  // Feed order: "Short tagged headline" first.
  await expect.poll(firstTitle).toBe("Short tagged headline");

  // pts → biggest first: "Another story" (score 10) stays second... 900 > 10, so feed order
  // is already pts-desc; title sort gives a clearer flip: "Another..." (a) first.
  await page.getByRole("button", { name: /^title/ }).click();
  await expect.poll(firstTitle).toBe("Another story without tags");
  // click again reverses
  await page.getByRole("button", { name: /^title/ }).click();
  await expect.poll(firstTitle).toBe("Short tagged headline");

  // selection follows the story through a sort
  await page.getByRole("button", { name: /^title/ }).click(); // asc: Another first
  await expect.poll(firstTitle).toBe("Another story without tags");
  await page.keyboard.press("j"); // cursor to row 2 = "Short tagged headline"
  await expect(page.locator(".grid-cols.row.selected .title")).toHaveText("Short tagged headline");
  await page.getByRole("button", { name: /^pts/ }).click(); // score desc: Short(900) first
  await expect.poll(firstTitle).toBe("Short tagged headline");
  await expect(page.locator(".grid-cols.row.selected .title")).toHaveText("Short tagged headline");

  // "#" resets to feed order
  await page.getByRole("button", { name: /^title/ });
  await page.getByRole("button", { name: "#", exact: true }).click();
  await expect.poll(firstTitle).toBe("Short tagged headline");
});
