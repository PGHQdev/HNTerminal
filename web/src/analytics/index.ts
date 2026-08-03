/**
 * PostHog analytics integration for HNTerminal.
 *
 * Design:
 * - All env vars are optional. Without VITE_PUBLIC_POSTHOG_KEY, every function
 *   is a no-op and the bundle is tree-shake-friendly (single import).
 * - Opt-out via localStorage key "hnterminal:analytics" = "off".
 * - Respects navigator.globalPrivacyControl (GPC) and Do Not Track.
 */

import posthog, { type PostHog } from "posthog-js";

const POSTHOG_KEY = import.meta.env.VITE_PUBLIC_POSTHOG_KEY as string | undefined;
const POSTHOG_HOST =
  (import.meta.env.VITE_PUBLIC_POSTHOG_HOST as string | undefined) ?? "https://app.posthog.com";
const OPTOUT_KEY = "hnterminal:analytics";
const DISABLED =
  import.meta.env.VITE_PUBLIC_POSTHOG_ENABLED === "false" || !POSTHOG_KEY;

let client: PostHog | null = null;

function privacyOptedOut(): boolean {
  try {
    if ((navigator as unknown as { globalPrivacyControl?: boolean }).globalPrivacyControl) return true;
    if (navigator.doNotTrack === "1") return true;
  } catch {
    // ignore
  }
  return false;
}

function userOptedOut(): boolean {
  try {
    return localStorage.getItem(OPTOUT_KEY) === "off";
  } catch {
    return false;
  }
}

export function isAnalyticsEnabled(): boolean {
  if (DISABLED) return false;
  if (privacyOptedOut()) return false;
  if (userOptedOut()) return false;
  return true;
}

/** Initialize PostHog. Safe to call multiple times (idempotent). */
export function initAnalytics(): void {
  if (client || DISABLED) return;
  if (!POSTHOG_KEY) return;

  try {
    posthog.init(POSTHOG_KEY, {
      api_host: POSTHOG_HOST,
      // We persist distinct_id ourselves for cross-session identity.
      persistence: "localStorage",
      // Disable automatic pageview — we fire our own with richer properties.
      capture_pageview: false,
      // Respect privacy signals.
      respect_dnt: true,
      // Opt out if requested before init.
      loaded: (ph) => {
        if (userOptedOut() || privacyOptedOut()) {
          ph.opt_out_capturing();
        }
      },
    });
    client = posthog;
  } catch {
    // analytics unavailable — app continues without it
  }
}

/** Dispose PostHog (call on app cleanup). */
export function disposeAnalytics(): void {
  if (!client) return;
  try {
    client.shutdown();
  } catch {
    // ignore
  }
  client = null;
}

/** Toggle opt-out. Returns the new enabled state. */
export function setAnalyticsOptOut(optOut: boolean): boolean {
  const enabled = !optOut;
  try {
    localStorage.setItem(OPTOUT_KEY, optOut ? "off" : "on");
  } catch {
    // ignore
  }
  if (client) {
    if (optOut) {
      client.opt_out_capturing();
    } else {
      client.opt_in_capturing();
    }
  }
  return enabled;
}

// ── Typed event helpers ──────────────────────────────────────────────

type Properties = Record<string, string | number | boolean | undefined | null>;

function capture(event: string, properties?: Properties): void {
  if (!client || !isAnalyticsEnabled()) return;
  try {
    client.capture(event, properties);
  } catch {
    // swallow — analytics must never break the app
  }
}

/** Identify a user (call with no arguments to reset to anonymous). */
export function identifyUser(distinctId?: string): void {
  if (!client) return;
  try {
    if (distinctId) {
      client.identify(distinctId);
    } else {
      client.reset();
    }
  } catch {
    // ignore
  }
}

// ── Domain events ────────────────────────────────────────────────────

export type SectionEvent = {
  sectionKey: string;
  sectionLabel: string;
  layout: string;
  theme: string;
};

export function trackSectionView(props: SectionEvent): void {
  capture("section_view", props);
}

export function trackPageView(props: SectionEvent): void {
  capture("$pageview", props);
}

export type StoryOpenEvent = {
  storyId: number;
  section: string;
  hasUrl: boolean;
  score: number;
  descendants: number;
  velocity: number;
  heat: number;
  controversy: number;
};

export function trackStoryOpen(props: StoryOpenEvent): void {
  capture("story_open", props);
}

export function trackStoryOpenExternal(storyId: number, domain: string): void {
  capture("story_open_external", { story_id: storyId, url_domain: domain });
}

export type SearchEvent = {
  queryLength: number;
  hitCount: number;
};

export function trackSearch(props: SearchEvent): void {
  capture("search", props);
}

export function trackSearchResultOpen(storyId: number, position: number): void {
  capture("search_result_open", { story_id: storyId, position });
}

export function trackThemeChange(fromTheme: string, toTheme: string): void {
  capture("theme_change", { from_theme: fromTheme, to_theme: toTheme });
}

export function trackLayoutChange(fromLayout: string, toLayout: string): void {
  capture("layout_change", { from_layout: fromLayout, to_layout: toLayout });
}

export function trackTopicFilter(section: string, topicTag: string): void {
  capture("topic_filter", { section, topic_tag: topicTag });
}

export type ErrorEvent = {
  errorType: string;
  errorMessage: string;
  section?: string;
};

export function trackError(props: ErrorEvent): void {
  capture("error", props);
}

export function trackPwaInstall(action: "prompted" | "dismissed" | "installed"): void {
  capture("pwa_install", { action });
}

export function trackPwaUpdate(action: "dismissed" | "reloaded"): void {
  capture("pwa_update", { action });
}

export function trackCommentCollapse(action: "collapse" | "expand"): void {
  capture("detail_comment_collapse", { action });
}

export function trackWriteAction(
  actionType: string,
  success: boolean,
  errorType?: string,
): void {
  capture("detail_write_action", {
    action_type: actionType,
    success,
    ...(errorType ? { error_type: errorType } : {}),
  });
}

export function trackFeatureRequestOpen(): void {
  capture("feature_request_open");
}

export function trackFeatureRequestSubmit(success: boolean): void {
  capture("feature_request_submit", { success });
}

export function trackSupportOpen(path: "widget" | "fallback-tab"): void {
  capture("support_open", { path });
}
