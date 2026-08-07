import { Dialog } from "@kobalte/core/dialog";
import { createEffect, For } from "solid-js";
import { findTheme, THEMES, type ThemeCollection, type ThemeId } from "./themes";

export type ThemePickerProps = {
  open: boolean;
  current: ThemeId;
  onOpenChange(open: boolean): void;
  onSelect(theme: ThemeId): void;
};

const COLLECTIONS: readonly { id: ThemeCollection; label: string }[] = [
  { id: "japan", label: "Japan" },
  { id: "classic-terminal", label: "Classic Terminal" },
  { id: "hacker-news", label: "Hacker News" },
];

export function ThemePicker(props: ThemePickerProps) {
  const optionRefs = new Map<ThemeId, HTMLButtonElement>();

  createEffect(() => {
    if (props.open) queueMicrotask(() => optionRefs.get(props.current)?.focus());
  });

  const moveFocus = (event: KeyboardEvent, current: ThemeId, delta: number) => {
    event.preventDefault();
    const index = THEMES.findIndex((theme) => theme.id === current);
    const next = THEMES[(index + delta + THEMES.length) % THEMES.length];
    optionRefs.get(next.id)?.focus();
  };

  return (
    <Dialog open={props.open} onOpenChange={props.onOpenChange}>
      <Dialog.Trigger class="theme-trigger" aria-label={`Theme: ${findTheme(props.current).name}`}>
        <svg class="trigger-icon" viewBox="0 0 16 16" aria-hidden="true">
          <circle cx="8" cy="8" r="6.5" fill="none" stroke="currentColor" stroke-width="1.5" />
          <path d="M8 1.5a6.5 6.5 0 0 1 0 13z" fill="currentColor" />
        </svg>
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay class="theme-overlay" />
        <div class="theme-positioner">
          {/* Kobalte's open auto-focus targets the first option; the effect
              above focuses the *current* one, so let it win. */}
          <Dialog.Content class="theme-dialog" onOpenAutoFocus={(event: Event) => event.preventDefault()}>
            <Dialog.Title>Choose theme</Dialog.Title>
            <div role="radiogroup" aria-label="Themes">
              <For each={COLLECTIONS}>
                {(collection) => (
                  <section class="theme-group" role="group" aria-label={collection.label}>
                    <h3>{collection.label}</h3>
                    <For each={THEMES.filter((theme) => theme.collection === collection.id)}>
                      {(theme) => (
                        <button
                          ref={(element) => optionRefs.set(theme.id, element)}
                          type="button"
                          class="theme-option"
                          role="radio"
                          aria-checked={props.current === theme.id}
                          aria-label={`${theme.name} ${theme.mode}`}
                          data-theme-option={theme.id}
                          onKeyDown={(event) => {
                            if (event.key === "ArrowDown" || event.key === "ArrowRight") moveFocus(event, theme.id, 1);
                            if (event.key === "ArrowUp" || event.key === "ArrowLeft") moveFocus(event, theme.id, -1);
                          }}
                          onClick={() => {
                            props.onSelect(theme.id);
                            props.onOpenChange(false);
                          }}
                        >
                          <span>{theme.name}</span>
                          <span>{theme.mode.toUpperCase()}</span>
                          <span class="theme-swatches" aria-hidden="true">
                            <For each={theme.swatches}>
                              {(color) => <i class="theme-swatch" style={{ background: color }} />}
                            </For>
                          </span>
                        </button>
                      )}
                    </For>
                  </section>
                )}
              </For>
            </div>
          </Dialog.Content>
        </div>
      </Dialog.Portal>
    </Dialog>
  );
}
