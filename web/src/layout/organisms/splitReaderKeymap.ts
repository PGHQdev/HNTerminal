// Pure keymap for the Split Reader layout (ticket 09).
//
// Kept side-effect-free so the layout keymap contract is unit-testable: the
// component applies the returned action to its own state/DOM. The capture-phase
// listener in SplitReader calls this and stopPropagation's when it returns a
// non-`none` action, so App's bubble-phase j/k handler does not double-fire.
//
// Contract (ticket 03 variant A): `h`/`l` switch pane focus; when the pane is
// focused `j`/`k` scroll the thread, otherwise they move the list cursor;
// `Enter`/`o`/`a` open the detail modal.

export type SplitFocus = "list" | "pane";

export type SplitKeyAction =
  | { kind: "none" }
  | { kind: "focus"; focus: SplitFocus }
  | { kind: "scroll"; delta: number }
  | { kind: "move"; delta: number }
  | { kind: "open" };

export function splitReaderKeyAction(focus: SplitFocus, key: string): SplitKeyAction {
  if (key === "h") return { kind: "focus", focus: "list" };
  if (key === "l") return { kind: "focus", focus: "pane" };
  const onPane = focus === "pane";
  if (key === "j") return onPane ? { kind: "scroll", delta: 1 } : { kind: "move", delta: 1 };
  if (key === "k") return onPane ? { kind: "scroll", delta: -1 } : { kind: "move", delta: -1 };
  if (key === "Enter" || key === "o" || key === "a") return { kind: "open" };
  return { kind: "none" };
}
