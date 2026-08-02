import { describe, expect, test } from "bun:test";
import { bannerMessage, listOfflineMiss, resolveBanner } from "../../src/pwa/status";

describe("listOfflineMiss", () => {
  test("is false when cached detail is open despite section error", () => {
    expect(
      listOfflineMiss({
        online: false,
        pageInFlight: false,
        accumulatedLength: 0,
        sectionError: true,
        detailCached: true,
      }),
    ).toBe(false);
  });

  test("is true when offline with empty list and section error", () => {
    expect(
      listOfflineMiss({
        online: false,
        pageInFlight: false,
        accumulatedLength: 0,
        sectionError: true,
        detailCached: false,
      }),
    ).toBe(true);
  });
});

describe("resolveBanner", () => {
  test("prefers offline-miss over hasCachedContent when offlineMiss is true", () => {
    expect(
      resolveBanner({ online: false, upstreamStale: true, hasCachedContent: true, offlineMiss: true }),
    ).toBe("offline-miss");
  });

  test("prefers offline-miss over other states", () => {
    expect(
      resolveBanner({ online: false, upstreamStale: true, hasCachedContent: false, offlineMiss: true }),
    ).toBe("offline-miss");
  });

  test("shows offline-cached when offline with content", () => {
    expect(
      resolveBanner({ online: false, upstreamStale: false, hasCachedContent: true, offlineMiss: false }),
    ).toBe("offline-cached");
  });

  test("shows upstream-stale only when online", () => {
    expect(
      resolveBanner({ online: true, upstreamStale: true, hasCachedContent: true, offlineMiss: false }),
    ).toBe("upstream-stale");
  });

  test("returns none when healthy online", () => {
    expect(
      resolveBanner({ online: true, upstreamStale: false, hasCachedContent: true, offlineMiss: false }),
    ).toBe("none");
  });
});

describe("bannerMessage", () => {
  test("maps kinds to exact copy", () => {
    expect(bannerMessage("upstream-stale")).toBe(
      "Showing cached data while Hacker News is unavailable.",
    );
    expect(bannerMessage("offline-cached")).toBe("Offline — showing cached data.");
    expect(bannerMessage("offline-miss")).toBe("Unavailable offline.");
    expect(bannerMessage("none")).toBeNull();
  });
});
