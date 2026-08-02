export const SUBMIT_VALIDATION_MESSAGE =
  "Submit needs a title and either a URL or text (not both)";

export type SubmitInput = { title: string; url?: string; text?: string };

export type SubmitValidationResult =
  | { ok: true; value: { title: string; url?: string; text?: string } }
  | { ok: false; message: string };

export function validateSubmit(input: SubmitInput): SubmitValidationResult {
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
