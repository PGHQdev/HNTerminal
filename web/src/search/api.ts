import type { SearchResponse } from "./types";

export function shouldFetchSearchQuery(q: string): boolean {
  return q.trim().length >= 2;
}

export async function fetchSearch(
  q: string,
  page = 0,
  signal?: AbortSignal,
): Promise<SearchResponse> {
  if (!shouldFetchSearchQuery(q)) {
    return { hits: [], page: 0, nbPages: 0 };
  }
  const params = new URLSearchParams({ q: q.trim(), page: String(page) });
  const res = await fetch(`/api/search?${params}`, { signal });
  if (!res.ok) {
    const body = await res.json().catch(() => null);
    throw new Error(body?.message ?? `search: ${res.status}`);
  }
  return res.json();
}
