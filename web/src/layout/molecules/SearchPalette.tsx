import { Dialog } from "@kobalte/core/dialog";
import { createEffect } from "solid-js";

export function SearchPalette(props: {
  open: boolean;
  query: string;
  onQuery: (q: string) => void;
  onOpenChange: (open: boolean) => void;
}) {
  let inputRef: HTMLInputElement | undefined;

  createEffect(() => {
    if (props.open) queueMicrotask(() => inputRef?.focus());
  });

  return (
    <Dialog open={props.open} onOpenChange={props.onOpenChange} modal={false}>
      <Dialog.Portal>
        <Dialog.Overlay class="search-palette-overlay" />
        <div class="search-palette-positioner">
          <Dialog.Content class="search-palette" aria-label="Search">
            <Dialog.Title class="search-palette-title">Search</Dialog.Title>
            <input
              ref={inputRef}
              class="search-palette-input"
              type="search"
              value={props.query}
              aria-label="Search Hacker News"
              placeholder="Search stories…"
              autocomplete="off"
              autocorrect="off"
              spellcheck={false}
              onInput={(e) => props.onQuery(e.currentTarget.value)}
              onKeyDown={(e) => {
                if (e.key === "Escape") {
                  e.stopPropagation();
                  props.onOpenChange(false);
                }
              }}
            />
          </Dialog.Content>
        </div>
      </Dialog.Portal>
    </Dialog>
  );
}
