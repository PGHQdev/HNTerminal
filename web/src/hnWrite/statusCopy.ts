import type { HnWriteErrorCode } from "./protocol";

const MESSAGES: Record<HnWriteErrorCode, string> = {
  not_logged_in: "Log in on Hacker News to continue",
  forbidden: "HN rejected that action (not allowed or too late)",
  not_found: "Item not found — try refreshing",
  csrf_missing: "Could not complete in-app — opening on HN",
  rate_limited: "Rate limited by HN — wait and try again",
  network: "Network error talking to HN",
  unsupported: "This action is unavailable — opening on HN",
};

export function statusMessage(code?: HnWriteErrorCode, fallback?: string): string {
  if (code && code in MESSAGES) {
    return MESSAGES[code];
  }
  return fallback ?? "Write action failed";
}
