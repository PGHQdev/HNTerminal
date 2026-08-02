import type { HnWriteTransport } from "./client";

export function detectTransport(): HnWriteTransport | null {
  const chromeApi = (globalThis as { chrome?: { runtime?: { sendMessage?: unknown } } }).chrome;
  if (!chromeApi?.runtime?.sendMessage) return null;
  // Extension messaging is wired in Task 5; until then degrade to deep links.
  return null;
}
