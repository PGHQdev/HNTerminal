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
};

export type DispatchResult =
  | { kind: "status"; message: string; clearPrompt: boolean }
  | { kind: "noop" };

export type CommandDef = {
  name: string;
  aliases?: string[];
  run: (ctx: CommandContext, args: string[]) => DispatchResult;
};
