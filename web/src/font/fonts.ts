// The font registry. Theme-registry precedent: `themes.ts`. Two shipped
// stacks only — fonts are stacks, not files, so nothing lands in the precache
// and offline needs no extra bytes. Anything else is a custom value: any
// locally installed family via `:font <name>`, falling back to the mono stack
// because the people who name a font are naming a mono.

export const FONT_IDS = ["sans", "mono"] as const;
export type FontId = (typeof FONT_IDS)[number];

export type FontDefinition = {
  id: FontId;
  name: string;
  tagline: string;
  stack: string;
};

export const DEFAULT_FONT: FontId = "mono";

export const SANS_STACK = '-apple-system, "Segoe UI", system-ui, sans-serif';
export const MONO_STACK = 'ui-monospace, "Cascadia Code", "SF Mono", Menlo, Consolas, monospace';

export const FONTS: readonly FontDefinition[] = [
  { id: "sans", name: "System Sans", tagline: "proportional, densest at 12px", stack: SANS_STACK },
  { id: "mono", name: "System Mono", tagline: "the terminal purist option", stack: MONO_STACK },
];

const FONT_ID_SET = new Set<string>(FONT_IDS);

export function isFontId(value: unknown): value is FontId {
  return typeof value === "string" && FONT_ID_SET.has(value);
}

export function findFont(id: FontId): FontDefinition {
  return FONTS.find((font) => font.id === id) ?? FONTS[0];
}

// Custom names go straight into a CSS custom property, so strip everything a
// font-family value can't legally contain rather than trusting the input.
export function normalizeFontValue(value: string): string | null {
  const trimmed = value.trim();
  if (isFontId(trimmed)) return trimmed;
  const cleaned = trimmed.replace(/["';:{}()<>\\/]/g, "").trim();
  return cleaned.length > 0 ? cleaned : null;
}

export function fontStackFor(value: string): string {
  if (isFontId(value)) return findFont(value).stack;
  return `"${value}", ${MONO_STACK}`;
}
