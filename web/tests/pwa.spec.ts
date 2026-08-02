/**
 * PWA tests require a production build — run:
 *   cd web && bun run build && bun run preview:pwa &
 *   PWA_PREVIEW=1 BASE_URL=http://127.0.0.1:4173 bunx playwright test tests/pwa.spec.ts
 */
import { expect, test, type Page } from "@playwright/test";
import { gridStories, searchDetail } from "./helpers";

function shouldSkipPwaTests(): boolean {
  if (process.env.PWA_PREVIEW === "1") return false;
  const base = process.env.BASE_URL ?? "http://localhost:8080";
  try {
    const url = new URL(base);
    const isLocal = url.hostname === "localhost" || url.hostname === "127.0.0.1";
    const isPreview = url.port === "4173";
    return isLocal && !isPreview;
  } catch {
    return false;
  }
}

async function waitForServiceWorker(page: Page) {
  await page.waitForFunction(async () => {
    const reg = await navigator.serviceWorker.getRegistration();
    return reg?.active != null;
  });
}

async function seedSectionCache(page: Page) {
  await page.evaluate(async (stories) => {
    const cache = await caches.open("api-section");
    const request = new Request(new URL("/api/section/top?page=0", location.origin).href);
    const body = JSON.stringify({
      stories,
      page: 0,
      pageSize: 100,
      total: stories.length,
      totalPages: 1,
      hasMore: false,
    });
    await cache.put(request, new Response(body, { headers: { "Content-Type": "application/json" } }));
  }, gridStories);
}

async function clearSectionCache(page: Page) {
  await page.evaluate(async () => {
    const cache = await caches.open("api-section");
    const keys = await cache.keys();
    await Promise.all(keys.map((key) => cache.delete(key)));
  });
}

async function seedItemCache(page: Page) {
  await page.evaluate(async (detail) => {
    const cache = await caches.open("api-item");
    const request = new Request(new URL("/api/item/42", location.origin).href);
    const body = JSON.stringify({ ...detail, title: "Cached item thread" });
    await cache.put(request, new Response(body, { headers: { "Content-Type": "application/json" } }));
  }, searchDetail);
}

test.describe("PWA", () => {
  test.beforeEach(({}, testInfo) => {
    test.skip(
      shouldSkipPwaTests(),
      "PWA tests require vite preview (BASE_URL=http://127.0.0.1:4173 or PWA_PREVIEW=1)",
    );
  });

  test("serves web manifest with standalone display", async ({ request }) => {
    const res = await request.get("/manifest.webmanifest");
    expect(res.ok()).toBeTruthy();
    const body = await res.json();
    expect(body.name).toBe("HNTerminal");
    expect(body.display).toBe("standalone");
    expect(body.theme_color).toBe("#030712");
  });

  test("registers a service worker", async ({ page }) => {
    await page.goto("/");
    await waitForServiceWorker(page);
    const hasReg = await page.evaluate(async () => !!(await navigator.serviceWorker.getRegistration()));
    expect(hasReg).toBe(true);
  });

  test("shows cached section while offline after first load", async ({ page, context }) => {
    await page.goto("/");
    await waitForServiceWorker(page);
    await page.reload();
    await page.waitForFunction(() => navigator.serviceWorker.controller != null);
    await seedSectionCache(page);
    await page.reload();
    await expect(page.getByText("Grid story one")).toBeVisible({ timeout: 15_000 });
    await context.setOffline(true);
    await page.addInitScript(() => {
      Object.defineProperty(navigator, "onLine", { get: () => false, configurable: true });
    });
    await page.reload();
    await expect(page.getByText("Grid story one")).toBeVisible();
    await expect(page.getByText(/Offline/i)).toBeVisible();
  });

  test("shows offline miss when section is not cached", async ({ page, context }) => {
    await page.goto("/");
    await waitForServiceWorker(page);
    await page.reload();
    await page.waitForFunction(() => navigator.serviceWorker.controller != null);
    await clearSectionCache(page);
    await context.setOffline(true);
    await page.addInitScript(() => {
      Object.defineProperty(navigator, "onLine", { get: () => false, configurable: true });
    });
    await page.reload();
    await expect(page.getByText("Unavailable offline.")).toBeVisible({ timeout: 15_000 });
  });

  test("serves cached item thread from service worker with no network request (CacheFirst)", async ({
    page,
  }) => {
    await page.goto("/");
    await waitForServiceWorker(page);
    await page.reload();
    await page.waitForFunction(() => navigator.serviceWorker.controller != null);
    await seedItemCache(page);

    // Sentinel: if the service worker goes to the network, this body is served
    // and the counter increments. A CacheFirst hit serves the seeded body and
    // never touches the network (Playwright routing does not see SW-served
    // responses), so the counter stays at zero.
    let networkHits = 0;
    await page.route("**/api/item/*", (route) => {
      networkHits += 1;
      void route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({ ...searchDetail, title: "From network" }),
      });
    });

    const result = await page.evaluate(async () => {
      const res = await fetch("/api/item/42");
      return { status: res.status, body: await res.json() };
    });

    expect(result.status).toBe(200);
    expect(result.body.title).toBe("Cached item thread");
    expect(networkHits).toBe(0);
  });

  // Follow-up: E2E for waiting-worker update flow is flaky without a test hook;
  // update wiring is covered in tests/unit/pwaRegister.test.ts.
});
