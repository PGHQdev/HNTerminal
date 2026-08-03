export const SECTION_KEYS = ["top", "new", "best", "ask", "show", "jobs"] as const;

export type SectionKey = (typeof SECTION_KEYS)[number];

export const DEFAULT_SECTION: SectionKey = "top";

export const SECTIONS: ReadonlyArray<{ key: SectionKey; label: string }> = [
  { key: "top", label: "Top" },
  { key: "new", label: "New" },
  { key: "best", label: "Best" },
  { key: "ask", label: "Ask" },
  { key: "show", label: "Show" },
  { key: "jobs", label: "Jobs" },
];

export function isSectionKey(value: string | undefined | null): value is SectionKey {
  return !!value && (SECTION_KEYS as readonly string[]).includes(value);
}

export function sectionPath(key: SectionKey): string {
  return `/${key}`;
}

/** Map a URL path to a section. Unknown / empty → default. */
export function sectionFromPath(pathname: string): SectionKey {
  const seg = pathname.replace(/^\/+|\/+$/g, "").split("/")[0] ?? "";
  return isSectionKey(seg) ? seg : DEFAULT_SECTION;
}
