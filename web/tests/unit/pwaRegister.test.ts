import { beforeEach, describe, expect, mock, test } from "bun:test";

let updateReload: boolean | undefined;
let triggerNeedRefresh: (() => void) | undefined;

mock.module("virtual:pwa-register", () => ({
  registerSW: (opts: { onNeedRefresh?: () => void; onOfflineReady?: () => void }) => {
    triggerNeedRefresh = opts.onNeedRefresh;
    return async (reload?: boolean) => {
      updateReload = reload;
    };
  },
}));

const { registerPwa } = await import("../../src/pwa/register");

describe("registerPwa", () => {
  beforeEach(() => {
    updateReload = undefined;
    triggerNeedRefresh = undefined;
  });

  test("onNeedRefresh callback fires when SW signals refresh", () => {
    const pwa = registerPwa();
    let refreshed = false;
    pwa.onNeedRefresh(() => {
      refreshed = true;
    });
    triggerNeedRefresh?.();
    expect(refreshed).toBe(true);
  });

  test("update calls registerSW reload", async () => {
    const pwa = registerPwa();
    pwa.update();
    await Promise.resolve();
    expect(updateReload).toBe(true);
  });
});
