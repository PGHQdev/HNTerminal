import { describe, expect, test } from "bun:test";
import {
  INSTALL_DISMISS_KEY,
  readInstallDismissed,
  shouldShowInstall,
  writeInstallDismissed,
} from "../../src/pwa/installPrompt";

function mem(initial: Record<string, string> = {}) {
  const store = { ...initial };
  return {
    getItem: (k: string) => (k in store ? store[k] : null),
    setItem: (k: string, v: string) => {
      store[k] = v;
    },
    store,
  };
}

describe("install prompt", () => {
  test("shows only when deferred and not dismissed", () => {
    expect(shouldShowInstall({ deferredPrompt: true, dismissed: false })).toBe(true);
    expect(shouldShowInstall({ deferredPrompt: true, dismissed: true })).toBe(false);
    expect(shouldShowInstall({ deferredPrompt: false, dismissed: false })).toBe(false);
  });

  test("persists dismiss flag", () => {
    const s = mem();
    expect(readInstallDismissed(s)).toBe(false);
    writeInstallDismissed(s);
    expect(s.store[INSTALL_DISMISS_KEY]).toBe("1");
    expect(readInstallDismissed(s)).toBe(true);
  });
});
