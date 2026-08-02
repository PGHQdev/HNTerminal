import { createSignal, Show } from "solid-js";
import type { createHnWriteClient } from "../../hnWrite/client";
import { runWriteAction } from "../../hnWrite/actions";
import { hnReplyUrl } from "../../hnWrite/deepLinks";
import { validateReply } from "../../hnWrite/replyValidation";

function openExternal(url: string) {
  window.open(url, "_blank", "noopener,noreferrer");
}

export function ReplyForm(props: {
  parentId: number;
  client: ReturnType<typeof createHnWriteClient>;
  onStatus: (message: string) => void;
  onClose?: () => void;
}) {
  const [text, setText] = createSignal("");
  const [pending, setPending] = createSignal(false);

  const submit = async () => {
    const validation = validateReply(text());
    if (!validation.ok) {
      props.onStatus(validation.message);
      return;
    }

    if (pending()) return;
    setPending(true);
    try {
      const result = await runWriteAction({
        client: props.client,
        op: "reply",
        payload: { parentId: props.parentId, text: validation.value.text },
        deepLinkUrl: hnReplyUrl(props.parentId),
        openExternal,
      });
      props.onStatus(result.message);
      if (result.kind === "ok") {
        setText("");
        props.onClose?.();
      }
    } finally {
      setPending(false);
    }
  };

  return (
    <form
      class="reply-form"
      aria-label="Reply"
      onSubmit={(e) => {
        e.preventDefault();
        void submit();
      }}
    >
      <label>
        reply
        <textarea
          class="submit-field"
          rows={3}
          value={text()}
          disabled={pending()}
          onInput={(e) => setText(e.currentTarget.value)}
        />
      </label>
      <div class="submit-actions">
        <button type="submit" class="write-act" disabled={pending()}>post</button>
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
