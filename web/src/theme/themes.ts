export const THEME_IDS = [
  "akihabara", "kanagawa-wave", "sakura", "matcha", "ronin",
  "ibm-blue", "monokai", "vt100", "amber-crt", "solarized-dark",
  "classic",
] as const;

export type ThemeId = (typeof THEME_IDS)[number];
export type ThemeCollection = "japan" | "classic-terminal" | "hacker-news";

export type ThemeDefinition = {
  id: ThemeId;
  name: string;
  collection: ThemeCollection;
  mode: "light" | "dark";
  swatches: readonly [string, string, string, string, string];
};

export const DEFAULT_THEME: ThemeId = "akihabara";

export const THEMES: readonly ThemeDefinition[] = [
  { id: "akihabara", name: "Akihabara", collection: "japan", mode: "dark", swatches: ["#030712", "#FF3B1F", "#36E7FF", "#FFE66A", "#FF55BD"] },
  { id: "kanagawa-wave", name: "Kanagawa Wave", collection: "japan", mode: "light", swatches: ["#DCEEF4", "#071F46", "#59CDF2", "#8A4300", "#A8153C"] },
  { id: "sakura", name: "Sakura", collection: "japan", mode: "light", swatches: ["#FFF7FA", "#F3B7CD", "#9D174D", "#006B8F", "#A74B00"] },
  { id: "matcha", name: "Matcha", collection: "japan", mode: "light", swatches: ["#F4F1DF", "#B5C79A", "#476B35", "#285F65", "#955600"] },
  { id: "ronin", name: "Ronin", collection: "japan", mode: "dark", swatches: ["#0B0C0E", "#DDD7CB", "#C23B3F", "#9DB6CD", "#C69B4B"] },
  { id: "ibm-blue", name: "IBM Blue", collection: "classic-terminal", mode: "dark", swatches: ["#061955", "#F2F6FF", "#5AF3FF", "#145BAB", "#FF6F7D"] },
  { id: "monokai", name: "Monokai", collection: "classic-terminal", mode: "dark", swatches: ["#272822", "#F8F8F2", "#A6E22E", "#F94A88", "#66D9EF"] },
  { id: "vt100", name: "VT100", collection: "classic-terminal", mode: "dark", swatches: ["#030303", "#E8EADF", "#7E8179", "#FFFFFF", "#D8DAD2"] },
  { id: "amber-crt", name: "Amber CRT", collection: "classic-terminal", mode: "dark", swatches: ["#110A01", "#FFB43B", "#9F7029", "#FFF0A3", "#FFC65E"] },
  { id: "solarized-dark", name: "Solarized Dark", collection: "classic-terminal", mode: "dark", swatches: ["#002B36", "#93A1A1", "#268BD2", "#B58900", "#F25F5C"] },
  { id: "classic", name: "Classic", collection: "hacker-news", mode: "light", swatches: ["#FF6600", "#F6F6EF", "#000000", "#984000", "#9D001B"] },
];

const THEME_ID_SET = new Set<string>(THEME_IDS);

export function isThemeId(value: unknown): value is ThemeId {
  return typeof value === "string" && THEME_ID_SET.has(value);
}

export function findTheme(id: ThemeId): ThemeDefinition {
  return THEMES.find((theme) => theme.id === id)!;
}
