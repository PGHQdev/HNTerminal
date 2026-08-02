import { createSignal, Show } from "solid-js";
import type { createHnWriteClient } from "../../hnWrite/client";
import { runWriteAction } from "../../hnWrite/actions";
import { hnEditUrl } from "../../hnWrite/deepLinks";

function openExternal(url: string) {
  window.open(url, "_blank", "noopener,noreferrer");
}

function commentPlainText(html: string): string {
  const parsed = new DOMParser().parseFromString(`<div>${html}</div>`, "text/html");
  return parsed.body.textContent ?? "";
}

export function EditForm(props: {
  itemId: number;
  initialHtml: string;
  client: ReturnType<typeof createHnWriteClient>;
  onStatus: (message: string) => void;
  onClose?: () => void;
}) {
  const [text, setText] = createSignal(commentPlainText(props.initialHtml));
  const [pending, setPending] = createSignal(false);

  const submit = async () => {
    const trimmed = text().trim();
    if (!trimmed) {
      props.onStatus("Comment text cannot be empty");
      return;
    }

    if (pending()) return;
    setPending(true);
    try {
      const result = await runWriteAction({
        client: props.client,
        op: "editComment",
        payload: { itemId: props.itemId, text: trimmed },
        deepLinkUrl: hnEditUrl(props.itemId),
        openExternal,
      });
      props.onStatus(result.message);
      if (result.kind === "ok") {
        props.onClose?.();
      }
    } finally {
      setPending(false);
    }
  };

  return (
    <form
      class="reply-form"
      aria-label="Edit comment"
      onSubmit={(e) => {
        e.preventDefault();
        void submit();
      }}
    >
      <label>
        edit
        <textarea
          class="submit-field"
          rows={3}
          value={text()}
          disabled={pending()}
          onInput={(e) => setText(e.currentTarget.value)}
        />
      </label>
      <div class="submit-actions">
        <button type="submit" class="write-act" disabled={pending()}>save</button>
        <Show when={props.onClose}>
          <button
            type="button"
            class="write-act"
            disabled={pending()}
            onClick={() => props.onClose?.()}
          >
            cancel
          </button>
        </Show>
      </div>
    </form>
  );
}
