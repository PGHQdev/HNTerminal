/** Build-time SPA origins allowed to message the extension (never use `*`). */
export const ALLOWED_ORIGINS = [
  "http://localhost:5173",
  // Production placeholder — replace with real HNTerminal origin before release (see README).
  "https://terminal.hnmax.app",
] as const;

export function isAllowedSender(origin: string): boolean {
  return (ALLOWED_ORIGINS as readonly string[]).includes(origin);
}
