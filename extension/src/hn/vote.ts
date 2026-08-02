import type { HnWriteResponse } from "../protocol";
import { HnFetchError } from "./fetch";
import { extractVotePath } from "./parse";

export type VoteDeps = {
  get: (path: string) => Promise<string>;
  requestId: string;
};

export async function vote(
  itemId: number,
  how: "up" | "un",
  deps: VoteDeps,
): Promise<HnWriteResponse> {
  const base = { v: 1 as const, requestId: deps.requestId };

  try {
    const html = await deps.get(`item?id=${itemId}`);
    const extracted = extractVotePath(html, itemId, how);
    if (!extracted.ok) {
      return { ...base, ok: false, code: extracted.code };
    }

    await deps.get(extracted.path);
    return { ...base, ok: true, data: { itemId } };
  } catch (err) {
    if (err instanceof HnFetchError) {
      return { ...base, ok: false, code: err.code };
    }
    return { ...base, ok: false, code: "network" };
  }
}
