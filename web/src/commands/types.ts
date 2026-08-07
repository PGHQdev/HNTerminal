export type CommandContext = {
  section: string;
  searchActive: boolean;
  analyticsEnabled: boolean;
  setAnalyticsOptOut: (optOut: boolean) => boolean;
  setSection: (key: string) => void;
  enterSearch: (query: string) => void;
  exitSearch: () => void;
  openThemePicker: () => void;
  setThemeById: (id: string) => boolean;
  openLayoutPicker: () => void;
  setLayoutById: (id: string) => boolean;
  openFontPicker: () => void;
  // Accepts a font id or a custom family name; returns the normalized value
  // that was applied, or null when the input reduces to nothing.
  setFont: (value: string) => string | null;
};

export type DispatchResult =
  | { kind: "status"; message: string; clearPrompt: boolean }
  | { kind: "noop" };

export type CommandDef = {
  name: string;
  aliases?: string[];
  run: (ctx: CommandContext, args: string[]) => DispatchResult;
};
