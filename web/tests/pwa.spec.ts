/**
 * PWA tests require a production build — run:
 *   cd web && bun run build && bun run preview:pwa &
 *   BASE_URL=http://127.0.0.1:4173 bunx playwright test tests/pwa.spec.ts
 */
import { expect, test, type Page } from "@playwright/test";
import { gridStories } from "./helpers";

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

test.describe("PWA", () => {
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
});
