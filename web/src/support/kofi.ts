/**
 * Ko-fi floating chat widget, loaded same-origin through the backend proxy
 * (/api/support/kofi.js) so adblock domain rules and strict CSP don't kill it.
 *
 * Theme adaptation: the widget's draw() accepts explicit colors. We read the
 * active theme's CSS variables and re-draw on theme change — write() replaces
 * the wrapper's innerHTML, so re-draw is the supported update path.
 *
 * The donation popup itself (ko-fi.com/<handle>) loads cross-origin; payments
 * must happen on ko-fi.com, so the proxy only covers first-party assets.
 */

import { trackSupportOpen } from "../analytics";

const SCRIPT_URL = "/api/support/kofi.js";
const USERNAME = import.meta.env.VITE_PUBLIC_KOFI_USERNAME ?? "pghqdev";

type KofiWidgetOverlay = {
  draw: (
    username: string,
    config: Record<string, string>,
    containerId?: string,
  ) => void;
};

declare global {
  interface Window {
    kofiWidgetOverlay?: KofiWidgetOverlay;
  }
}

let loadPromise: Promise<boolean> | null = null;
let drawn = false;

function themeColors(): { bg: string; fg: string } {
  const cs = getComputedStyle(document.documentElement);
  // --theme-link pops against every palette (cyan on dark, navy on light);
  // --theme-bg is its natural contrast in every shipped theme.
  const bg = cs.getPropertyValue("--theme-link").trim();
  const fg = cs.getPropertyValue("--theme-bg").trim();
  return { bg: bg || "#323842", fg: fg || "#ffffff" };
}

function loadScript(): Promise<boolean> {
  if (loadPromise) return loadPromise;
  if (!USERNAME) {
    loadPromise = Promise.resolve(false);
    return loadPromise;
  }
  loadPromise = new Promise((resolve) => {
    const el = document.createElement("script");
    el.src = SCRIPT_URL;
    el.async = true;
    el.onload = () => resolve(true);
    // Proxy down / adblock hosts-file fallthrough — the page must not care.
    el.onerror = () => resolve(false);
    document.head.appendChild(el);
  });
  return loadPromise;
}

async function draw(): Promise<void> {
  if (!(await loadScript()) || !window.kofiWidgetOverlay) return;
  const { bg, fg } = themeColors();
  window.kofiWidgetOverlay.draw(USERNAME, {
    type: "floating-chat",
    "floating-chat.donateButton.text": "Support me",
    "floating-chat.donateButton.background-color": bg,
    "floating-chat.donateButton.text-color": fg,
    // Empty: the widget's default pulls Google Fonts, which our CSP would
    // block; the app ships its own system font stack anyway.
    "floating-chat.stylesheets": "[]",
  });
  drawn = true;
}

/** Mount the widget once. No-op when already drawn or proxy unavailable. */
export function mountKofi(): void {
  if (drawn) return;
  void draw();
}

/** Re-draw with the current theme's colors. Call after every theme change. */
export function refreshKofiTheme(): void {
  if (!drawn) return;
  void draw();
}

/**
 * Open the donation popup. The widget's donate button lives in a same-origin
 * iframe it wrote itself, so we can click it programmatically to toggle the
 * popup — the same code path a manual click takes. Falls back to a plain
 * ko-fi.com tab when the widget is unavailable (proxy down, script blocked).
 */
export function openSupport(): void {
  if (drawn) {
    try {
      const iframe = document.querySelector<HTMLIFrameElement>(
        'iframe[id^="kofi-wo-container"]',
      );
      const doc = iframe?.contentDocument;
      const btn = doc?.querySelector<HTMLElement>('[id$="-donate-button"]');
      if (btn) {
        btn.click();
        trackSupportOpen("widget");
        return;
      }
    } catch {
      // fall through to the tab fallback
    }
  }
  trackSupportOpen("fallback-tab");
  window.open(`https://ko-fi.com/${USERNAME}`, "_blank", "noopener,noreferrer");
}
