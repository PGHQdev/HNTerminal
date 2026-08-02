import type { HnWriteResponse } from "../protocol";
import { HnFetchError } from "./fetch";

export function extractCommentHmac(html: string): string | null {
  const formRe = /<form\b[^>]*\baction=["'][^"']*comment["'][^>]*>([\s\S]*?)<\/form>/i;
  const formMatch = html.match(formRe);
  if (!formMatch) return null;

  const hmacRe = /<input\b[^>]*\bname=["']hmac["'][^>]*\bvalue=["']([^"']+)["'][^>]*>/i;
  const hmacMatch = formMatch[1].match(hmacRe);
  if (!hmacMatch) {
    const altRe = /<input\b[^>]*\bvalue=["']([^"']+)["'][^>]*\bname=["']hmac["'][^>]*>/i;
    const altMatch = formMatch[1].match(altRe);
    return altMatch?.[1] ?? null;
  }

  return hmacMatch[1];
}

export type ReplyDeps = {
  get: (path: string) => Promise<string>;
  post: (path: string, body: Record<string, string>) => Promise<void>;
  requestId: string;
};

export async function reply(
  parentId: number,
  text: string,
  deps: ReplyDeps,
): Promise<HnWriteResponse> {
  const base = { v: 1 as const, requestId: deps.requestId };

  try {
    let html = await deps.get(`item?id=${parentId}`);
    let hmac = extractCommentHmac(html);
    if (!hmac) {
      html = await deps.get(`reply?id=${parentId}`);
      hmac = extractCommentHmac(html);
    }
    if (!hmac) {
      return { ...base, ok: false, code: "csrf_missing" };
    }

    await deps.post("comment", {
      parent: String(parentId),
      hmac,
      text,
      goto: `item?id=${parentId}`,
    });

    return { ...base, ok: true, data: { parentId } };
  } catch (err) {
    if (err instanceof HnFetchError) {
      return { ...base, ok: false, code: err.code };
    }
    return { ...base, ok: false, code: "network" };
  }
}
