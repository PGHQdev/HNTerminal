export const INSTALL_DISMISS_KEY = "hnterminal:pwa-install-dismissed";

export function shouldShowInstall(opts: { deferredPrompt: boolean; dismissed: boolean }): boolean {
  return opts.deferredPrompt && !opts.dismissed;
}

export function readInstallDismissed(storage: { getItem(k: string): string | null }): boolean {
  try {
    return storage.getItem(INSTALL_DISMISS_KEY) === "1";
  } catch {
    return false;
  }
}

export function writeInstallDismissed(storage: { setItem(k: string, v: string): void }): void {
  try {
    storage.setItem(INSTALL_DISMISS_KEY, "1");
  } catch {
    // ignore
  }
}
