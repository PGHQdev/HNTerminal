import { trackSupportOpen } from "../analytics";

const SCRIPT_URL = "https://storage.ko-fi.com/cdn/scripts/overlay-widget.js";
const USERNAME = "pghqdev";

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

function loadScript(): Promise<boolean> {
  if (loadPromise) return loadPromise;
  loadPromise = new Promise((resolve) => {
    const el = document.createElement("script");
    el.src = SCRIPT_URL;
    el.async = true;
    el.onload = () => resolve(true);
    el.onerror = () => resolve(false);
    document.head.appendChild(el);
  });
  return loadPromise;
}

async function ensureDrawn(): Promise<boolean> {
  if (drawn && window.kofiWidgetOverlay) return true;
  if (!(await loadScript()) || !window.kofiWidgetOverlay) return false;
  window.kofiWidgetOverlay.draw(USERNAME, {
    type: "floating-chat",
    "floating-chat.donateButton.text": "Support me",
    "floating-chat.donateButton.background-color": "#323842",
    "floating-chat.donateButton.text-color": "#fff",
  });
  drawn = true;
  return true;
}

function clickWidgetDonate(): boolean {
  try {
    const iframe = document.querySelector<HTMLIFrameElement>(
      'iframe[id^="kofi-wo-container"]',
    );
    const btn = iframe?.contentDocument?.querySelector<HTMLElement>(
      '[id$="-donate-button"]',
    );
    if (!btn) return false;
    btn.click();
    return true;
  } catch {
    return false;
  }
}

/** Open the Ko-fi donation popup from the sidebar Support me button. */
export function openSupport(): void {
  void (async () => {
    if ((await ensureDrawn()) && clickWidgetDonate()) {
      trackSupportOpen("widget");
      return;
    }
    trackSupportOpen("fallback-tab");
    window.open(`https://ko-fi.com/${USERNAME}`, "_blank", "noopener,noreferrer");
  })();
}
