// PROTOTYPE — stub organism for ticket 04 (picker + command surface). Its only
// job is to make a layout switch *visible* so the picker, :layout command, and
// L shortcut can be judged. The real Split Reader (ticket 03's variant A:
// calm pane, skeleton loading, cursor+1 prefetch, h/l focus) is captured on
// throwaway branch `prototype/split-reader-pane` and gets rebuilt properly.
import { For } from "solid-js";
import type { Story } from "../types";
import { hostname } from "../format";
import "../layout-picker.css";

export function SplitReaderStub(props: { rows: Story[]; cursor: number }) {
  return (
    <div class="psr variant-a" data-focus="list" style={{ height: "100%" }}>
      <div class="psr-list">
        <For each={props.rows}>
          {(s, i) => (
            <div class="psr-row" classList={{ cursor: i() === props.cursor }}>
              <span class="psr-rank">{String(i() + 1).padStart(2, "0")}</span>
              <span class="psr-title">{s.title}</span>
              <span class="psr-cmt">{s.descendants}</span>
              <span class="psr-domain">{hostname(s.url)}</span>
            </div>
          )}
        </For>
      </div>
      <div class="psr-pane">
        <div class="psr-pane-head">
          <span class="psr-meta-idle">Split Reader — stub pane</span>
        </div>
        <div class="psr-scroller">
          <p class="psr-empty">
            The live-follow discussion pane lands here. Behavior was prototyped and
            locked on branch <code>prototype/split-reader-pane</code>: calm swap
            (previous thread dims), skeleton loading, braille header spinner,
            cursor+1 prefetch, h/l pane focus, j/k scrolls the thread, Enter opens
            the modal.
          </p>
        </div>
      </div>
    </div>
  );
}
