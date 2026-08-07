/**
 * PostHog analytics for HNTerminal.
 *
 * - The public project token is baked in for production builds; dev builds
 *   are no-op unless VITE_PUBLIC_POSTHOG_KEY is set explicitly.
 * - Kill switch: VITE_PUBLIC_POSTHOG_ENABLED=false at build time.
 * - Opt-out: localStorage hnterminal:analytics=off, :analytics off, GPC, DNT.
 * - Properties are snake_case for PostHog query consistency.
 */

import posthog, { type PostHog } from "posthog-js";

// Public by design (PostHog's auth model) — safe to commit. See ADR-0008.
const DEFAULT_POSTHOG_KEY = "phc_uxeae3ZaTN8WMMSXmDvzzZYfuzjAA2hxvQgJekPw7h7p";

const POSTHOG_KEY =
  (import.meta.env.VITE_PUBLIC_POSTHOG_KEY as string | undefined) ??
  (import.meta.env.PROD ? DEFAULT_POSTHOG_KEY : undefined);
/** Ingestion host (not the app UI). US cloud default. */
const POSTHOG_HOST =
  (import.meta.env.VITE_PUBLIC_POSTHOG_HOST as string | undefined) ?? "https://us.i.posthog.com";
const OPTOUT_KEY = "hnterminal:analytics";
const DISABLED =
  import.meta.env.VITE_PUBLIC_POSTHOG_ENABLED === "false" || !POSTHOG_KEY;

let client: PostHog | null = null;

function privacyOptedOut(): boolean {
  try {
    if ((navigator as unknown as { globalPrivacyControl?: boolean }).globalPrivacyControl) {
      return true;
    }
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
  if (client || DISABLED || !POSTHOG_KEY) return;
  // Do not load the SDK at all when privacy signals or local opt-out say no.
  if (privacyOptedOut() || userOptedOut()) return;

  try {
    posthog.init(POSTHOG_KEY, {
      api_host: POSTHOG_HOST,
      persistence: "localStorage",
      capture_pageview: false,
      capture_exceptions: true,
      respect_dnt: true,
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
  try {
    localStorage.setItem(OPTOUT_KEY, optOut ? "off" : "on");
  } catch {
    // ignore
  }
  if (optOut) {
    if (client) {
      try {
        client.opt_out_capturing();
      } catch {
        // ignore
      }
    }
    return false;
  }
  // Opting back in: init if we never loaded (privacy was on or first enable).
  if (!client && !DISABLED && POSTHOG_KEY && !privacyOptedOut()) {
    initAnalytics();
  } else if (client) {
    try {
      client.opt_in_capturing();
    } catch {
      // ignore
    }
  }
  return isAnalyticsEnabled();
}

type Properties = Record<string, string | number | boolean | undefined | null>;

function capture(event: string, properties?: Properties): void {
  if (!client || !isAnalyticsEnabled()) return;
  try {
    client.capture(event, properties);
  } catch {
    // swallow — analytics must never break the app
  }
}

export function identifyUser(distinctId?: string): void {
  if (!client || !isAnalyticsEnabled()) return;
  try {
    if (distinctId) client.identify(distinctId);
    else client.reset();
  } catch {
    // ignore
  }
}

export type SectionEvent = {
  section_key: string;
  section_label: string;
  layout: string;
  theme: string;
};

export function trackSectionView(props: SectionEvent): void {
  capture("section_view", props);
}

export function trackPageView(props: SectionEvent): void {
  const pathname =
    typeof window !== "undefined" ? window.location.pathname : undefined;
  const href = typeof window !== "undefined" ? window.location.href : undefined;
  capture("$pageview", {
    ...props,
    $pathname: pathname,
    $current_url: href,
  });
}

export type StoryOpenEvent = {
  story_id: number;
  section: string;
  has_url: boolean;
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

export function trackSearch(queryLength: number, hitCount: number): void {
  capture("search", { query_length: queryLength, hit_count: hitCount });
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

export function trackFontChange(fromFont: string, toFont: string): void {
  capture("font_change", { from_font: fromFont, to_font: toFont });
}

export function trackTopicFilter(section: string, topicTag: string): void {
  capture("topic_filter", { section, topic_tag: topicTag });
}

export function trackError(
  errorType: string,
  errorMessage: string,
  section?: string,
): void {
  capture("error", {
    error_type: errorType,
    error_message: errorMessage,
    section,
  });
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

export function trackWaitlistOpen(): void {
  capture("waitlist_open");
}

export function trackWaitlistSubmit(success: boolean, interestCount: number): void {
  capture("waitlist_submit", { success, interest_count: interestCount });
}

export function trackSupportOpen(path: "widget" | "fallback-tab"): void {
  capture("support_open", { path });
}
