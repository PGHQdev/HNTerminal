/** Parse HN `user` cookie value (`user=NAME&...` or `NAME&...`). */
export function parseUsernameFromCookieValue(
  value: string | null | undefined,
): string | null {
  if (!value) return null;
  const trimmed = value.trim();
  if (!trimmed) return null;

  const userPrefix = trimmed.match(/^user=([^&]+)/);
  if (userPrefix) return userPrefix[1];

  const amp = trimmed.indexOf("&");
  const name = amp >= 0 ? trimmed.slice(0, amp) : trimmed;
  return name || null;
}
