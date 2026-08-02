import type { HnWriteErrorCode } from "../protocol";

const HN_ORIGIN = "https://news.ycombinator.com";
const FETCH_TIMEOUT_MS = 15_000;

export class HnFetchError extends Error {
  constructor(readonly code: HnWriteErrorCode) {
    super(code);
    this.name = "HnFetchError";
  }
}

let fetchImpl: typeof fetch = globalThis.fetch.bind(globalThis);

export function setFetch(impl: typeof fetch): void {
  fetchImpl = impl;
}

export function resetFetch(): void {
  fetchImpl = globalThis.fetch.bind(globalThis);
}

function hnUrl(path: string): string {
  if (path.startsWith("http://") || path.startsWith("https://")) {
    return path;
  }
  return `${HN_ORIGIN}/${path.replace(/^\//, "")}`;
}

export async function hnGet(path: string): Promise<string> {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), FETCH_TIMEOUT_MS);

  try {
    const res = await fetchImpl(hnUrl(path), {
      credentials: "include",
      signal: controller.signal,
    });

    if (res.status === 429) {
      throw new HnFetchError("rate_limited");
    }
    if (!res.ok) {
      throw new HnFetchError("network");
    }

    return await res.text();
  } catch (err) {
    if (err instanceof HnFetchError) throw err;
    throw new HnFetchError("network");
  } finally {
    clearTimeout(timeout);
  }
}
