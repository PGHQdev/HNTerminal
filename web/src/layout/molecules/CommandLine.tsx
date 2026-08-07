import { onMount } from "solid-js";
import "../cmdline.css";

export const CMDLINE_PREFIX = ">";

export type CommandLineHandle = { focus: () => void; blur: () => void };

export function CommandLine(props: {
  status: string;
  value: string;
  onValue: (v: string) => void;
  onSubmit: (line: string) => void;
  onReady?: (handle: CommandLineHandle) => void;
}) {
  let inputRef: HTMLInputElement | undefined;

  onMount(() => {
    props.onReady?.({
      focus: () => inputRef?.focus(),
      blur: () => inputRef?.blur(),
    });
  });

  const multiline = () => props.status.includes("\n");

  return (
    <footer class="cmdline" classList={{ "cmdline--multiline": multiline() }}>
      <label class="cmdline-field">
        <span class="cmdline-prefix" aria-hidden="true">
          {CMDLINE_PREFIX}
        </span>
        <input
          ref={inputRef}
          class="cmdline-input"
          type="text"
          value={props.value}
          aria-label="Search or command"
          placeholder=": command or search · ? for help · t themes · L layouts · F fonts"
          autocomplete="off"
          autocorrect="off"
          spellcheck={false}
          onInput={(e) => props.onValue(e.currentTarget.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              props.onSubmit(props.value);
            }
          }}
        />
      </label>
      <div class="cmdline-status" role="status" aria-live="polite">
        {props.status}
      </div>
    </footer>
  );
}
