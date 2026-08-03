import { createEffect, createSignal, Show } from "solid-js";
import { Dialog } from "@kobalte/core/dialog";
import { trackFeatureRequestOpen, trackFeatureRequestSubmit } from "../../analytics";

type SubmitState = "idle" | "sending" | "sent" | "error";

const MAX = 2000;

export function FeatureRequestDialog(props: {
  open: boolean;
  onOpenChange(open: boolean): void;
  context: { section: string; layout: string; theme: string };
}) {
  const [message, setMessage] = createSignal("");
  const [state, setState] = createSignal<SubmitState>("idle");
  let area: HTMLTextAreaElement | undefined;

  // Reset for a fresh request on each open (nb. effect also runs on close —
  // harmless, the next open re-enters anyway).
  createEffect(() => {
    if (props.open) {
      setMessage("");
      setState("idle");
      trackFeatureRequestOpen();
      queueMicrotask(() => area?.focus());
    }
  });

  const submit = async () => {
    const text = message().trim();
    if (!text || state() === "sending") return;
    setState("sending");
    try {
      const res = await fetch("/api/feedback", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ message: text, ...props.context }),
      });
      if (!res.ok) throw new Error(`feedback: ${res.status}`);
      setState("sent");
      trackFeatureRequestSubmit(true);
      setTimeout(() => props.onOpenChange(false), 900);
    } catch {
      setState("error");
      trackFeatureRequestSubmit(false);
    }
  };

  return (
    <Dialog open={props.open} onOpenChange={props.onOpenChange}>
      <Dialog.Portal>
        <Dialog.Overlay class="theme-overlay" />
        <div class="theme-positioner">
          <Dialog.Content class="theme-dialog freq-dialog">
            <Dialog.Title>Request a feature</Dialog.Title>
            <p class="freq-hint">
              What should HNTerminal do that it doesn't? Sent with your section, layout, and theme as context.
            </p>
            <textarea
              ref={area}
              class="freq-area"
              maxlength={MAX}
              rows={5}
              placeholder="e.g. I wish the grid showed comment velocity next to score…"
              value={message()}
              onInput={(e) => setMessage(e.currentTarget.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) {
                  e.preventDefault();
                  void submit();
                }
              }}
            />
            <div class="freq-footer">
              <span class="freq-count" aria-hidden="true">
                {message().length}/{MAX}
              </span>
              <Show when={state() === "error"}>
                <span class="freq-error">Couldn't send — try again in a moment.</span>
              </Show>
              <button
                type="button"
                class="freq-send"
                disabled={message().trim() === "" || state() === "sending" || state() === "sent"}
                onClick={() => void submit()}
              >
                {state() === "sending" ? "Sending…" : state() === "sent" ? "Sent ✓" : "Send ⌘⏎"}
              </button>
            </div>
          </Dialog.Content>
        </div>
      </Dialog.Portal>
    </Dialog>
  );
}
