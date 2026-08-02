import { findCommand, helpText } from "./registry";
import type { CommandContext, DispatchResult } from "./types";

export { helpText };

export function parseAndDispatch(line: string, ctx: CommandContext): DispatchResult {
  const trimmed = line.trim();
  if (!trimmed) {
    return { kind: "noop" };
  }

  const tokens = trimmed.split(/\s+/);
  const cmd = findCommand(tokens[0]);
  if (cmd) {
    return cmd.run(ctx, tokens.slice(1));
  }

  ctx.enterSearch(trimmed);
  return { kind: "status", message: "search", clearPrompt: true };
}
