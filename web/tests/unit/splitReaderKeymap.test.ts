import { describe, expect, test } from "bun:test";
import { splitReaderKeyAction } from "../../src/layout/organisms/splitReaderKeymap";

describe("splitReaderKeyAction", () => {
  test("h/l switch pane focus from either focus", () => {
    expect(splitReaderKeyAction("list", "h")).toEqual({ kind: "focus", focus: "list" });
    expect(splitReaderKeyAction("list", "l")).toEqual({ kind: "focus", focus: "pane" });
    expect(splitReaderKeyAction("pane", "h")).toEqual({ kind: "focus", focus: "list" });
    expect(splitReaderKeyAction("pane", "l")).toEqual({ kind: "focus", focus: "pane" });
  });

  test("j/k move the cursor when the list is focused", () => {
    expect(splitReaderKeyAction("list", "j")).toEqual({ kind: "move", delta: 1 });
    expect(splitReaderKeyAction("list", "k")).toEqual({ kind: "move", delta: -1 });
  });

  test("j/k scroll the thread when the pane is focused", () => {
    expect(splitReaderKeyAction("pane", "j")).toEqual({ kind: "scroll", delta: 1 });
    expect(splitReaderKeyAction("pane", "k")).toEqual({ kind: "scroll", delta: -1 });
  });

  test("Enter/o/a open the modal from either focus", () => {
    for (const key of ["Enter", "o", "a"]) {
      expect(splitReaderKeyAction("list", key)).toEqual({ kind: "open" });
      expect(splitReaderKeyAction("pane", key)).toEqual({ kind: "open" });
    }
  });

  test("unowned keys are none", () => {
    expect(splitReaderKeyAction("list", "x")).toEqual({ kind: "none" });
    expect(splitReaderKeyAction("pane", "?")).toEqual({ kind: "none" });
    expect(splitReaderKeyAction("list", "/")).toEqual({ kind: "none" });
  });
});
