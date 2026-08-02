import { expect, test, type Page } from "@playwright/test";

// Split Reader behavior spec (ticket 09). Covers the acceptance list:
//   - switch to Split Reader → j/k → pane fills
//   - revisit same story → no second /api/item network request (LRU)
//   - fast j-sweep → no doubled fetches for the same id (debounce + abort)
//   - viewport <1100px → single column (fold)
//   - infinite scroll loads page 2 (onVisibleIndex obligation)
//   - modal reply flow unchanged from the Split Reader
//   - selection-carry: cursor mid-list → split-reader → same story highlighted
//     → back to classic-grid → still highlighted (ticket 06 gap-filler)

const WIDE = { width: 1400, height: 800 };

function mkStories(n: number, start = 1) {
  return Array.from({ length: n }, (_, i) => {
    const id = start + i;
    return {
      id,
      title: `Story ${id}`,
      url: `https://example.com/${id}`,
      score: 10 + (id % 50),
      descendants: id,
      by: `user${id}`,
      time: 1_800_000_000 + id,
      type: "story",
      velocity: id % 5,
      heat: 0.5,
      controversy: id % 3 === 0 ? 1.2 : 0.2,
    };
  });
}

function itemDetailFor(id: number) {
  return {
    id,
    title: `Story ${id}`,
    url: `https://example.com/${id}`,
    points: 10 + (id % 50),
    by: `user${id}`,
    author: { id: `user${id}`, created: 1_700_000_000, karma: 100 + id },
    controversy: 0.2,
    comments: [
      {
        id: id * 1000 + 1,
        by: `commenter${id}`,
        text: `<p>Thread body for story ${id}.</p>`,
        time: 1_800_000_000 + id,
        children: [],
      },
    ],
  };
}

async function stubCommon(page: Page, stories = mkStories(12)) {
  await page.route("**/api/section/*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        stories,
        page: 0,
        pageSize: 100,
        total: stories.length,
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
  // Per-id item detail so each thread is distinguishable.
  await page.route("**/api/item/*", (route) => {
    const url = new URL(route.request().url());
    const id = Number(url.pathname.split("/").pop());
    return route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify(itemDetailFor(id)),
    });
  });
  return stories;
}

async function switchToSplitReader(page: Page) {
  await page.keyboard.press("/");
  await page.locator("input.cmdline-input").fill("layout split-reader");
  await page.keyboard.press("Enter");
  await page.keyboard.press("Escape");
  await expect(page.locator("html")).toHaveAttribute("data-layout", "split-reader");
}

async function switchToClassicGrid(page: Page) {
  await page.keyboard.press("/");
  await page.locator("input.cmdline-input").fill("layout classic-grid");
  await page.keyboard.press("Enter");
  await page.keyboard.press("Escape");
  await expect(page.locator("html")).toHaveAttribute("data-layout", "classic-grid");
}

test.beforeEach(async ({ page }) => {
  await page.setViewportSize(WIDE);
});

test("switch to split reader, move cursor, pane fills with the thread", async ({ page }) => {
  const stories = await stubCommon(page);
  await page.goto("/");
  await expect(page.locator(".row").first()).toBeVisible();
  await switchToSplitReader(page);

  // Pane starts idle; after the debounce the cursor's thread lands.
  await expect(page.locator(".psr-scroller")).toContainText(/Move the cursor|Thread body/);
  await expect(page.locator(".psr-scroller")).toContainText(`Thread body for story ${stories[0].id}.`, {
    timeout: 5_000,
  });

  // j moves the list cursor; the pane follows to the next story after debounce.
  await page.keyboard.press("j");
  await expect(page.locator(".psr-scroller")).toContainText(
    `Thread body for story ${stories[1].id}.`,
    { timeout: 5_000 },
  );
});

test("revisiting a story serves the cached thread with no second network request", async ({ page }) => {
  const stories = await stubCommon(page);
  const targetId = stories[0].id;
  const seen = new Map<number, number>();
  page.on("request", (req) => {
    const url = new URL(req.url());
    if (url.pathname.startsWith("/api/item/")) {
      const id = Number(url.pathname.split("/").pop());
      seen.set(id, (seen.get(id) ?? 0) + 1);
    }
  });
  await page.goto("/");
  await switchToSplitReader(page);
  // Wait for the initial thread (and its cursor+1 prefetch) to land.
  await expect(page.locator(".psr-scroller")).toContainText(`Thread body for story ${targetId}.`, {
    timeout: 5_000,
  });
  await page.waitForTimeout(600);
  const initialTargetHits = seen.get(targetId) ?? 0;

  // Move away to a different story, let it load, then come back.
  await page.keyboard.press("j");
  await expect(page.locator(".psr-scroller")).toContainText(
    `Thread body for story ${stories[1].id}.`,
    { timeout: 5_000 },
  );
  await page.waitForTimeout(600);
  await page.keyboard.press("k");
  await expect(page.locator(".psr-scroller")).toContainText(`Thread body for story ${targetId}.`, {
    timeout: 5_000,
  });
  await page.waitForTimeout(600);

  // The target thread was served from the LRU on revisit: no extra hit.
  expect(seen.get(targetId) ?? 0).toBe(initialTargetHits);
});

test("a fast j-sweep produces no doubled fetches for the same id", async ({ page }) => {
  await stubCommon(page);
  const requested: number[] = [];
  page.on("request", (req) => {
    const url = new URL(req.url());
    if (url.pathname.startsWith("/api/item/")) {
      requested.push(Number(url.pathname.split("/").pop()));
    }
  });
  await page.goto("/");
  await switchToSplitReader(page);
  // Let the initial commit + prefetch settle before the sweep.
  await page.waitForTimeout(700);

  // Sweep the cursor rapidly; the debounce should collapse the moves into one
  // committed fetch, never requesting the same id twice.
  for (let i = 0; i < 4; i++) await page.keyboard.press("j");
  await page.waitForTimeout(700);

  const counts = new Map<number, number>();
  for (const id of requested) counts.set(id, (counts.get(id) ?? 0) + 1);
  for (const [id, n] of counts) expect(n, `id ${id} requested ${n} times`).toBeLessThanOrEqual(1);
});

test("folds to a single column below 1100px", async ({ page }) => {
  await stubCommon(page);
  await page.goto("/");
  await switchToSplitReader(page);
  await expect(page.locator(".psr-row").first()).toBeVisible();
  await expect(page.locator(".psr-pane")).toBeVisible();

  await page.setViewportSize({ width: 1000, height: 800 });
  await expect(page.locator(".psr-pane")).toBeHidden();
  await expect(page.locator(".psr-fold-hint")).toBeVisible();
  // j/k still move the cursor in the folded (list-only) state.
  const firstRank = await page.locator(".psr-row.cursor .psr-rank").textContent();
  await page.keyboard.press("j");
  await expect(page.locator(".psr-row.cursor .psr-rank")).not.toHaveText(firstRank ?? "");
});

test("infinite scroll still loads page 2 in the split reader", async ({ page }) => {
  const requested: number[] = [];
  await page.route("**/api/section/*", async (route) => {
    const url = new URL(route.request().url());
    const p = Number(url.searchParams.get("page") ?? "0");
    requested.push(p);
    const stories = p === 0 ? mkStories(100, 0) : p === 1 ? mkStories(100, 100) : [];
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        stories,
        page: p,
        pageSize: 100,
        total: 200,
        totalPages: 2,
        hasMore: p === 0,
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
  await page.route("**/api/item/*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify(itemDetailFor(1)),
    }),
  );

  await page.goto("/");
  await switchToSplitReader(page);
  await expect.poll(() => requested).toContain(1);
});

test("modal reply flow is unchanged from the split reader", async ({ page }) => {
  await stubCommon(page);
  await page.goto("/");
  await switchToSplitReader(page);
  await expect(page.locator(".psr-scroller")).toContainText(/Thread body for story/, { timeout: 5_000 });

  // Enter opens the detail modal (layout-owned key, deferred to the modal).
  await page.keyboard.press("Enter");
  await expect(page.locator(".detail")).toBeVisible({ timeout: 5_000 });
  await expect(page.locator(".detail .dmeta")).toBeVisible();
  await expect(page.locator(".detail .comment .ctext")).toBeVisible();

  // The reply affordance is present and opens the reply form (modal write flow).
  const reply = page.locator(".detail .comment .write-act").first();
  await expect(reply).toContainText(/reply/);
  await reply.click();
  await expect(page.locator(".detail .reply-form textarea")).toBeVisible();
});

test("selection carries across layout switches (ticket 06 gap-filler)", async ({ page }) => {
  const stories = await stubCommon(page);
  await page.goto("/");
  await expect(page.locator(".row").first()).toBeVisible();

  // Move the cursor mid-list in Classic Grid.
  await page.keyboard.press("j");
  await page.keyboard.press("j");
  await page.keyboard.press("j");
  const classicSelected = await page.locator(".row.selected .title").first().textContent();

  // Switch to Split Reader → same story highlighted.
  await switchToSplitReader(page);
  await expect(page.locator(".psr-row.cursor .psr-title")).toHaveText(classicSelected ?? "");
  // And it's the right story by id (rank 4 → Story with id stories[3].id).
  const expectedId = stories[3].id;
  await expect(page.locator(".psr-row.cursor .psr-title")).toHaveText(`Story ${expectedId}`);

  // Switch back → still highlighted in Classic Grid.
  await switchToClassicGrid(page);
  await expect(page.locator(".row.selected .title").first()).toHaveText(classicSelected ?? "");
  await expect(page.locator("html")).toHaveAttribute("data-layout", "classic-grid");
});

test("pane content with long unbreakable strings never moves the divider", async ({ page }) => {
  const stories = await stubCommon(page);
  // Story 3's thread carries the worst offenders: a bare URL and a wide <pre>.
  const evilDetail = itemDetailFor(stories[2].id);
  evilDetail.comments = [
    {
      id: 999_001,
      by: "breaker",
      text: `<p>https://example.com/${"a".repeat(400)}</p><pre>${"x".repeat(500)}</pre>`,
      time: 1_800_000_000,
      children: [],
    },
  ];
  await page.route(`**/api/item/${stories[2].id}`, (route) =>
    route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(evilDetail) }),
  );

  await page.goto("/");
  await expect(page.locator(".row").first()).toBeVisible();
  await switchToSplitReader(page);
  await expect(page.locator(".psr-scroller")).toContainText("Thread body for story", { timeout: 5_000 });

  const widthBefore = await page.locator(".psr-list").evaluate((el) => el.getBoundingClientRect().width);

  await page.keyboard.press("j");
  await page.keyboard.press("j"); // cursor onto story 3, the evil thread
  await expect(page.locator(".psr-scroller")).toContainText("aaaa", { timeout: 5_000 });

  const widthAfter = await page.locator(".psr-list").evaluate((el) => el.getBoundingClientRect().width);
  expect(widthAfter).toBe(widthBefore);

  // The whole document must never gain a horizontal scrollbar from pane content.
  const overflow = await page.evaluate(
    () => document.scrollingElement!.scrollWidth - document.scrollingElement!.clientWidth,
  );
  expect(overflow).toBeLessThanOrEqual(0);
});
