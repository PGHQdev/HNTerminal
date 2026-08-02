export const REPLY_VALIDATION_MESSAGE = "Reply cannot be empty";

export type ReplyValidationResult =
  | { ok: true; value: { text: string } }
  | { ok: false; message: string };

export function validateReply(text: string): ReplyValidationResult {
  const trimmed = text.trim();
  if (!trimmed) {
    return { ok: false, message: REPLY_VALIDATION_MESSAGE };
  }
  return { ok: true, value: { text: trimmed } };
}
