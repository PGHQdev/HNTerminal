import type { HnWriteResponse } from "../protocol";
import { HnFetchError } from "./fetch";

function extractHiddenInput(html: string, name: string): string | null {
  const formRe = /<form\b[^>]*\baction=["'][^"']*\bx\b[^>]*>([\s\S]*?)<\/form>/i;
  const formMatch = html.match(formRe);
  if (!formMatch) return null;

  const inputRe = new RegExp(
    `<input\\b[^>]*\\bname=["']${name}["'][^>]*\\bvalue=["']([^"']+)["'][^>]*>`,
    "i",
  );
  const inputMatch = formMatch[1].match(inputRe);
  if (inputMatch) return inputMatch[1];

  const altRe = new RegExp(
    `<input\\b[^>]*\\bvalue=["']([^"']+)["'][^>]*\\bname=["']${name}["'][^>]*>`,
    "i",
  );
  return formMatch[1].match(altRe)?.[1] ?? null;
}

export function extractEditFnid(html: string): string | null {
  return extractHiddenInput(html, "fnid");
}

export function extractEditFnop(html: string): string | null {
  return extractHiddenInput(html, "fnop");
}

export type EditDeps = {
  get: (path: string) => Promise<string>;
  post: (path: string, body: Record<string, string>) => Promise<void>;
  requestId: string;
};

export async function editComment(
  itemId: number,
  text: string,
  deps: EditDeps,
): Promise<HnWriteResponse> {
  const base = { v: 1 as const, requestId: deps.requestId };

  try {
    const html = await deps.get(`edit?id=${itemId}`);
    const fnid = extractEditFnid(html);
    if (!fnid) {
      return { ...base, ok: false, code: "forbidden" };
    }

    const fnop = extractEditFnop(html) ?? "edit-page";
    await deps.post("x", { fnid, fnop, text });

    return { ...base, ok: true, data: { itemId } };
  } catch (err) {
    if (err instanceof HnFetchError) {
      return { ...base, ok: false, code: err.code };
    }
    return { ...base, ok: false, code: "network" };
  }
}
