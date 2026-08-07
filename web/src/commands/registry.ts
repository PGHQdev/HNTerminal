import type { CommandContext, CommandDef, DispatchResult } from "./types";
import { SECTION_KEYS, isSectionKey } from "../section/sections";

export { SECTION_KEYS };

function runSearch(ctx: CommandContext, args: string[]): DispatchResult {
  ctx.enterSearch(args.join(" "));
  return { kind: "status", message: "search", clearPrompt: true };
}

function runSection(ctx: CommandContext, args: string[]): DispatchResult {
  const raw = args[0];
  if (!raw) {
    return { kind: "status", message: "section: unknown", clearPrompt: false };
  }
  const key = raw.toLowerCase();
  if (!isSectionKey(key)) {
    return { kind: "status", message: `section: unknown ${raw}`, clearPrompt: false };
  }
  ctx.setSection(key);
  return { kind: "status", message: key, clearPrompt: true };
}

function runTheme(ctx: CommandContext, args: string[]): DispatchResult {
  if (args.length === 0) {
    ctx.openThemePicker();
    return { kind: "status", message: "theme", clearPrompt: true };
  }
  const id = args[0];
  if (!ctx.setThemeById(id)) {
    return { kind: "status", message: `theme: unknown ${id}`, clearPrompt: false };
  }
  return { kind: "status", message: id, clearPrompt: true };
}

function runLayout(ctx: CommandContext, args: string[]): DispatchResult {
  if (args.length === 0) {
    ctx.openLayoutPicker();
    return { kind: "status", message: "layout", clearPrompt: true };
  }
  const id = args[0];
  if (!ctx.setLayoutById(id)) {
    return { kind: "status", message: `layout: unknown ${id}`, clearPrompt: false };
  }
  return { kind: "status", message: id, clearPrompt: true };
}

function runFont(ctx: CommandContext, args: string[]): DispatchResult {
  if (args.length === 0) {
    ctx.openFontPicker();
    return { kind: "status", message: "font", clearPrompt: true };
  }
  const applied = ctx.setFont(args.join(" "));
  if (!applied) {
    return { kind: "status", message: `font: unknown ${args.join(" ")}`, clearPrompt: false };
  }
  return { kind: "status", message: applied, clearPrompt: true };
}

function runClear(ctx: CommandContext): DispatchResult {
  if (ctx.searchActive) {
    ctx.exitSearch();
  }
  return { kind: "status", message: "clear", clearPrompt: true };
}

function runAnalytics(ctx: CommandContext, args: string[]): DispatchResult {
  const sub = args[0]?.toLowerCase();
  if (sub === "off") {
    ctx.setAnalyticsOptOut(true);
    return { kind: "status", message: "analytics: disabled", clearPrompt: true };
  }
  if (sub === "on") {
    ctx.setAnalyticsOptOut(false);
    return { kind: "status", message: "analytics: enabled", clearPrompt: true };
  }
  const enabled = ctx.analyticsEnabled;
  return {
    kind: "status",
    message: enabled ? "analytics: enabled" : "analytics: disabled",
    clearPrompt: true,
  };
}

function stub(message: string): DispatchResult {
  return { kind: "status", message, clearPrompt: true };
}

export const COMMANDS: CommandDef[] = [
  { name: "search", run: runSearch },
  { name: "section", run: runSection },
  ...SECTION_KEYS.map((key) => ({
    name: key,
    run: (ctx: CommandContext) => runSection(ctx, [key]),
  })),
  { name: "theme", run: runTheme },
  { name: "help", run: () => ({ kind: "status", message: helpText(), clearPrompt: true }) },
  { name: "clear", run: runClear },
  { name: "layout", run: runLayout },
  { name: "font", run: runFont },
  { name: "analytics", run: runAnalytics },
  { name: "filter", run: () => stub("topic: use the topics row for now") },
  { name: "topic", run: () => stub("topic: use the topics row for now") },
  { name: "rising", run: () => stub("rising: automatic when wide; toggle later") },
];

export function helpText(): string {
  return [
    "commands (/ focuses prompt)",
    "  search <query>     enter search mode",
    "  section <name>     top new best ask show jobs",
    "  theme [id]         open picker or set theme",
    "  layout [id]        open picker or set layout (classic-grid, split-reader)",
    "  font [id|name]     open picker or set font (sans, mono, or any installed font)",
    "  analytics [on|off]  show status or toggle analytics tracking",
    "  help               this list",
    "  clear              exit search mode",
    "  filter|topic       (stub) topic filter",
    "  rising             (stub) rising toggle",
    "keys: / s : focus · ? help · t theme · L layout · F font",
  ].join("\n");
}

const lookup = new Map<string, CommandDef>();
for (const cmd of COMMANDS) {
  lookup.set(cmd.name.toLowerCase(), cmd);
  for (const alias of cmd.aliases ?? []) {
    lookup.set(alias.toLowerCase(), cmd);
  }
}

export function findCommand(token: string): CommandDef | undefined {
  return lookup.get(token.toLowerCase());
}
