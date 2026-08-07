import { Dialog } from "@kobalte/core/dialog";
import { createEffect, For, Show } from "solid-js";
import { findFont, FONTS, fontStackFor, isFontId, type FontId } from "./fonts";
import "./font-picker.css";

export type FontPickerProps = {
  open: boolean;
  // A FontId or a custom family name — whatever the preference currently holds.
  current: string;
  onOpenChange(open: boolean): void;
  onSelect(font: string): void;
};

// Thin by design, like LayoutPicker: a list, not a showcase. Each option
// renders in its own stack — the row is the preview.
export function FontPicker(props: FontPickerProps) {
  const optionRefs = new Map<FontId, HTMLButtonElement>();
  const isCustom = () => !isFontId(props.current);

  createEffect(() => {
    if (props.open) {
      queueMicrotask(() => {
        const target = isFontId(props.current) ? props.current : FONTS[0].id;
        optionRefs.get(target)?.focus();
      });
    }
  });

  const moveFocus = (event: KeyboardEvent, current: FontId, delta: number) => {
    event.preventDefault();
    const index = FONTS.findIndex((font) => font.id === current);
    const next = FONTS[(index + delta + FONTS.length) % FONTS.length];
    optionRefs.get(next.id)?.focus();
  };

  return (
    <Dialog open={props.open} onOpenChange={props.onOpenChange}>
      <Dialog.Trigger class="theme-trigger" aria-label={`Font: ${isFontId(props.current) ? findFont(props.current).name : props.current}`}>
        <svg class="trigger-icon" viewBox="0 0 16 16" aria-hidden="true">
          <text x="8" y="12" text-anchor="middle" font-size="11" font-weight="700" fill="currentColor">Aa</text>
        </svg>
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay class="theme-overlay" />
        <div class="theme-positioner">
          {/* Kobalte's open auto-focus targets the first option; the effect
              above focuses the *current* one, so let it win. */}
          <Dialog.Content class="theme-dialog" onOpenAutoFocus={(event: Event) => event.preventDefault()}>
            <Dialog.Title>Choose font</Dialog.Title>
            <div class="font-list" role="radiogroup" aria-label="Fonts">
              <For each={FONTS}>
                {(font) => (
                  <button
                    ref={(element) => optionRefs.set(font.id, element)}
                    type="button"
                    class="font-option"
                    role="radio"
                    aria-checked={props.current === font.id}
                    data-font-option={font.id}
                    onKeyDown={(event) => {
                      if (event.key === "ArrowDown" || event.key === "ArrowRight") moveFocus(event, font.id, 1);
                      if (event.key === "ArrowUp" || event.key === "ArrowLeft") moveFocus(event, font.id, -1);
                    }}
                    onClick={() => {
                      props.onSelect(font.id);
                      props.onOpenChange(false);
                    }}
                  >
                    <span class="font-option-name" style={{ "font-family": font.stack }}>{font.name}</span>
                    <span class="font-option-tagline">{font.tagline}</span>
                    <span class="font-option-sample" style={{ "font-family": font.stack }} aria-hidden="true">
                      Show HN: 0123 ilI1 O0 — points/hr
                    </span>
                    <span class="font-option-active" aria-hidden="true">
                      {props.current === font.id ? "●" : ""}
                    </span>
                  </button>
                )}
              </For>
              <Show when={isCustom()}>
                <div class="font-option" role="radio" aria-checked="true" data-font-option="custom">
                  <span class="font-option-name" style={{ "font-family": fontStackFor(props.current) }}>
                    {props.current}
                  </span>
                  <span class="font-option-tagline">custom, from this device</span>
                  <span class="font-option-active" aria-hidden="true">●</span>
                </div>
              </Show>
            </div>
            <p class="font-custom-hint">:font &lt;name&gt; — any font installed on this device</p>
          </Dialog.Content>
        </div>
      </Dialog.Portal>
    </Dialog>
  );
}
