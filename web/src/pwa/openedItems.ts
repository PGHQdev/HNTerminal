export const OPENED_ITEMS_KEY = "hnterminal:pwa-opened-items";
export const OPENED_ITEMS_CAP = 15;

export function readOpenedItems(storage: { getItem(k: string): string | null }): number[] {
  try {
    const raw = storage.getItem(OPENED_ITEMS_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw) as unknown;
    if (!Array.isArray(parsed)) return [];
    return parsed.filter((x): x is number => typeof x === "number" && Number.isFinite(x));
  } catch {
    return [];
  }
}

export function rememberOpenedItem(
  storage: { getItem(k: string): string | null; setItem(k: string, v: string): void },
  id: number,
): number[] {
  const next = [id, ...readOpenedItems(storage).filter((x) => x !== id)].slice(0, OPENED_ITEMS_CAP);
  try {
    storage.setItem(OPENED_ITEMS_KEY, JSON.stringify(next));
  } catch {
    // ignore
  }
  return next;
}

export function itemApiPaths(ids: number[]): string[] {
  return ids.map((id) => `/api/item/${id}`);
}
