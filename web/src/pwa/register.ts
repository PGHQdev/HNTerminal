import { registerSW } from "virtual:pwa-register";

export type PwaController = {
  onNeedRefresh: (cb: () => void) => void;
  onOfflineReady: (cb: () => void) => void;
  update: () => void;
};

export function registerPwa(): PwaController {
  let needRefreshCb: (() => void) | null = null;
  let offlineReadyCb: (() => void) | null = null;
  let updateSW: (reloadPage?: boolean) => Promise<void> = async () => {};

  updateSW = registerSW({
    immediate: true,
    onNeedRefresh() {
      needRefreshCb?.();
    },
    onOfflineReady() {
      offlineReadyCb?.();
    },
  });

  return {
    onNeedRefresh: (cb) => {
      needRefreshCb = cb;
    },
    onOfflineReady: (cb) => {
      offlineReadyCb = cb;
    },
    update: () => {
      void updateSW(true);
    },
  };
}

let singleton: PwaController | null = null;

export function getPwa(): PwaController {
  if (!singleton) singleton = registerPwa();
  return singleton;
}
