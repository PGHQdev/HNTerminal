import { createEffect, createSignal, For, Show } from "solid-js";
import { Dialog } from "@kobalte/core/dialog";
import { trackWaitlistOpen, trackWaitlistSubmit } from "../../analytics";

type SubmitState = "idle" | "sending" | "sent" | "error";

// HN native types first, then backend/tags.go's topic vocabulary — keep in
// sync with the classifier's tag slugs so alert preferences line up with the
// tags stories actually carry.
const HN_TYPES = ["ask-hn", "show-hn", "jobs"];
const TOPICS = [
  "machine-learning",
  "llm",
  "javascript",
  "python",
  "rust",
  "golang",
  "compilers",
  "devops",
  "startups",
  "business",
  "databases",
  "hardware",
  "security",
  "open-source",
  "policy",
  "science",
];

export function WaitlistDialog(props: {
  open: boolean;
  onOpenChange(open: boolean): void;
}) {
  const [email, setEmail] = createSignal("");
  const [picked, setPicked] = createSignal<ReadonlySet<string>>(new Set());
  const [state, setState] = createSignal<SubmitState>("idle");
  let field: HTMLInputElement | undefined;

  createEffect(() => {
    if (props.open) {
      setEmail("");
      setPicked(new Set<string>());
      setState("idle");
      trackWaitlistOpen();
      queueMicrotask(() => field?.focus());
    }
  });

  const toggle = (tag: string) => {
    const next = new Set(picked());
    if (next.has(tag)) next.delete(tag);
    else next.add(tag);
    setPicked(next);
  };

  const validEmail = () => /.+@.+/.test(email().trim());

  const submit = async () => {
    if (!validEmail() || state() === "sending") return;
    setState("sending");
    try {
      const res = await fetch("/api/waitlist", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email: email().trim(), interests: [...picked()] }),
      });
      if (!res.ok) throw new Error(`waitlist: ${res.status}`);
      setState("sent");
      trackWaitlistSubmit(true, picked().size);
      setTimeout(() => props.onOpenChange(false), 900);
    } catch {
      setState("error");
      trackWaitlistSubmit(false, picked().size);
    }
  };

  const group = (label: string, tags: string[]) => (
    <fieldset class="wl-group">
      <legend class="wl-legend">{label}</legend>
      <div class="wl-grid">
        <For each={tags}>
          {(tag) => (
            <label class="wl-option">
              <input
                type="checkbox"
                checked={picked().has(tag)}
                onChange={() => toggle(tag)}
              />
              <span>{tag}</span>
            </label>
          )}
        </For>
      </div>
    </fieldset>
  );

  return (
    <Dialog open={props.open} onOpenChange={props.onOpenChange}>
      <Dialog.Portal>
        <Dialog.Overlay class="theme-overlay" />
        <div class="theme-positioner">
          <Dialog.Content class="theme-dialog freq-dialog">
            <Dialog.Title>Join the waitlist</Dialog.Title>
            <p class="freq-hint">
              Hacker News alerts, straight to your inbox. Pick what you care about — we'll email you when it ships.
            </p>
            <input
              ref={field}
              class="wl-email"
              type="email"
              placeholder="you@example.com"
              value={email()}
              onInput={(e) => setEmail(e.currentTarget.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) {
                  e.preventDefault();
                  void submit();
                }
              }}
            />
            {group("hn types", HN_TYPES)}
            {group("topics", TOPICS)}
            <p class="wl-privacy">
              Used only for these alerts — see the <a href="/privacy">privacy policy</a>.
            </p>
            <div class="freq-footer">
              <Show when={state() === "error"}>
                <span class="freq-error">Couldn't join — try again in a moment.</span>
              </Show>
              <button
                type="button"
                class="freq-send"
                disabled={!validEmail() || state() === "sending" || state() === "sent"}
                onClick={() => void submit()}
              >
                {state() === "sending" ? "Joining…" : state() === "sent" ? "Joined ✓" : "Join ⌘⏎"}
              </button>
            </div>
          </Dialog.Content>
        </div>
      </Dialog.Portal>
    </Dialog>
  );
}
