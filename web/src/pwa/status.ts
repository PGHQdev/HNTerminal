export type BannerKind = "none" | "upstream-stale" | "offline-cached" | "offline-miss";

/** True when offline with no list rows and a failed section fetch, unless detail is cached. */
export function listOfflineMiss(input: {
  online: boolean;
  pageInFlight: boolean;
  accumulatedLength: number;
  sectionError: boolean;
  detailCached: boolean;
}): boolean {
  return (
    !input.online &&
    !input.pageInFlight &&
    input.accumulatedLength === 0 &&
    input.sectionError &&
    !input.detailCached
  );
}

export function resolveBanner(input: {
  online: boolean;
  upstreamStale: boolean;
  hasCachedContent: boolean;
  offlineMiss: boolean;
}): BannerKind {
  if (input.offlineMiss) return "offline-miss";
  if (!input.online && input.hasCachedContent) return "offline-cached";
  if (input.online && input.upstreamStale) return "upstream-stale";
  return "none";
}

export function bannerMessage(kind: BannerKind): string | null {
  switch (kind) {
    case "upstream-stale":
      return "Showing cached data while Hacker News is unavailable.";
    case "offline-cached":
      return "Offline — showing cached data.";
    case "offline-miss":
      return "Unavailable offline.";
    default:
      return null;
  }
}
