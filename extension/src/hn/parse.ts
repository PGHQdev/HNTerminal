export type ExtractVotePathResult =
  | { ok: true; path: string }
  | { ok: false; code: "csrf_missing" | "forbidden" };

export function extractVotePath(
  html: string,
  itemId: number,
  how: "up" | "un",
): ExtractVotePathResult {
  const prefix = how === "up" ? "up" : "un";
  const anchorRe = new RegExp(
    `<a\\b[^>]*\\bid=["']${prefix}_${itemId}["'][^>]*>`,
    "i",
  );
  const anchorMatch = html.match(anchorRe);
  if (!anchorMatch) {
    return { ok: false, code: "csrf_missing" };
  }

  const anchor = anchorMatch[0];
  if (/\bnosee\b/i.test(anchor)) {
    return { ok: false, code: "forbidden" };
  }

  const hrefMatch = anchor.match(/\bhref=["']([^"']+)["']/i);
  if (!hrefMatch) {
    return { ok: false, code: "csrf_missing" };
  }

  return { ok: true, path: hrefMatch[1] };
}
