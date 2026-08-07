import { Dialog } from "@kobalte/core/dialog";
import { createEffect, For } from "solid-js";
import { findLayout, LAYOUTS, type LayoutId } from "./layouts";
import "./layout-picker.css";

export type LayoutPickerProps = {
  open: boolean;
  current: LayoutId;
  onOpenChange(open: boolean): void;
  onSelect(layout: LayoutId): void;
};

// Thin by design (Q5 of the map's grilling): a list, not a showcase — no
// previews. Previews are fog for when the roster grows past two.
export function LayoutPicker(props: LayoutPickerProps) {
  const optionRefs = new Map<LayoutId, HTMLButtonElement>();

  createEffect(() => {
    if (props.open) queueMicrotask(() => optionRefs.get(props.current)?.focus());
  });

  const moveFocus = (event: KeyboardEvent, current: LayoutId, delta: number) => {
    event.preventDefault();
    const index = LAYOUTS.findIndex((layout) => layout.id === current);
    const next = LAYOUTS[(index + delta + LAYOUTS.length) % LAYOUTS.length];
    optionRefs.get(next.id)?.focus();
  };

  return (
    <Dialog open={props.open} onOpenChange={props.onOpenChange}>
      <Dialog.Trigger class="theme-trigger" aria-label={`Layout: ${findLayout(props.current).name}`}>
        <svg class="trigger-icon" viewBox="0 0 16 16" aria-hidden="true">
          <rect x="2" y="2" width="5.5" height="5.5" rx="1" fill="none" stroke="currentColor" stroke-width="1.5" />
          <rect x="8.5" y="2" width="5.5" height="5.5" rx="1" fill="none" stroke="currentColor" stroke-width="1.5" />
          <rect x="2" y="8.5" width="5.5" height="5.5" rx="1" fill="none" stroke="currentColor" stroke-width="1.5" />
          <rect x="8.5" y="8.5" width="5.5" height="5.5" rx="1" fill="none" stroke="currentColor" stroke-width="1.5" />
        </svg>
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay class="theme-overlay" />
        <div class="theme-positioner">
          {/* Kobalte's open auto-focus targets the first option; the effect
              above focuses the *current* one, so let it win. */}
          <Dialog.Content class="theme-dialog" onOpenAutoFocus={(event: Event) => event.preventDefault()}>
            <Dialog.Title>Choose layout</Dialog.Title>
            <div class="layout-list" role="radiogroup" aria-label="Layouts">
              <For each={LAYOUTS}>
                {(layout) => (
                  <button
                    ref={(element) => optionRefs.set(layout.id, element)}
                    type="button"
                    class="layout-option"
                    role="radio"
                    aria-checked={props.current === layout.id}
                    data-layout-option={layout.id}
                    onKeyDown={(event) => {
                      if (event.key === "ArrowDown" || event.key === "ArrowRight") moveFocus(event, layout.id, 1);
                      if (event.key === "ArrowUp" || event.key === "ArrowLeft") moveFocus(event, layout.id, -1);
                    }}
                    onClick={() => {
                      props.onSelect(layout.id);
                      props.onOpenChange(false);
                    }}
                  >
                    <span class="layout-option-name">{layout.name}</span>
                    <span class="layout-option-tagline">{layout.tagline}</span>
                    <span class="layout-option-hint">{layout.hint}</span>
                    <span class="layout-option-active" aria-hidden="true">
                      {props.current === layout.id ? "●" : ""}
                    </span>
                  </button>
                )}
              </For>
            </div>
          </Dialog.Content>
        </div>
      </Dialog.Portal>
    </Dialog>
  );
}
