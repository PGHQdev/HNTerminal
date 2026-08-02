import type { HnWriteResponse } from "../protocol";
import { HnFetchError } from "./fetch";

export const SUBMIT_VALIDATION_MESSAGE =
  "Submit needs a title and either a URL or text (not both)";

export type SubmitInput = { title: string; url?: string; text?: string };

export type SubmitValidationResult =
  | { ok: true; value: { title: string; url?: string; text?: string } }
  | { ok: false; message: string };

export function validateSubmitInput(input: SubmitInput): SubmitValidationResult {
  const title = input.title.trim();
  const url = (input.url ?? "").trim();
  const text = (input.text ?? "").trim();
  const hasUrl = url.length > 0;
  const hasText = text.length > 0;

  if (!title || (hasUrl && hasText) || (!hasUrl && !hasText)) {
    return { ok: false, message: SUBMIT_VALIDATION_MESSAGE };
  }

  return {
    ok: true,
    value: hasUrl ? { title, url } : { title, text },
  };
}

function extractHiddenInput(html: string, name: string): string | null {
  const formRe = /<form\b[^>]*\baction=["'][^"']*\br\b[^>]*>([\s\S]*?)<\/form>/i;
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

export function extractFnid(html: string): string | null {
  return extractHiddenInput(html, "fnid");
}

export function extractFnop(html: string): string | null {
  return extractHiddenInput(html, "fnop");
}

export type SubmitDeps = {
  get: (path: string) => Promise<string>;
  post: (path: string, body: Record<string, string>) => Promise<void>;
  requestId: string;
};

export async function submit(
  input: { title: string; url?: string; text?: string },
  deps: SubmitDeps,
): Promise<HnWriteResponse> {
  const base = { v: 1 as const, requestId: deps.requestId };

  const validation = validateSubmitInput(input);
  if (!validation.ok) {
    return { ...base, ok: false, code: "unsupported", message: validation.message };
  }

  const { title, url, text } = validation.value;

  try {
    const html = await deps.get("submit");
    const fnid = extractFnid(html);
    if (!fnid) {
      return { ...base, ok: false, code: "csrf_missing" };
    }

    const fnop = extractFnop(html) ?? "submit-page";
    const body: Record<string, string> = { fnid, fnop, title };
    if (url) {
      body.url = url;
    } else if (text) {
      body.text = text;
    }

    await deps.post("r", body);

    return { ...base, ok: true };
  } catch (err) {
    if (err instanceof HnFetchError) {
      return { ...base, ok: false, code: err.code };
    }
    return { ...base, ok: false, code: "network" };
  }
}
