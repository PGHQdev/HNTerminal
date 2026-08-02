import { createSignal, Show } from "solid-js";
import type { createHnWriteClient } from "../../hnWrite/client";
import { runWriteAction } from "../../hnWrite/actions";
import { hnSubmitUrl } from "../../hnWrite/deepLinks";
import { validateSubmit } from "../../hnWrite/submitValidation";

function openExternal(url: string) {
  window.open(url, "_blank", "noopener,noreferrer");
}

export function SubmitForm(props: {
  client: ReturnType<typeof createHnWriteClient>;
  onStatus: (message: string) => void;
  onClose?: () => void;
}) {
  const [title, setTitle] = createSignal("");
  const [url, setUrl] = createSignal("");
  const [text, setText] = createSignal("");
  const [pending, setPending] = createSignal(false);

  const submit = async () => {
    const validation = validateSubmit({
      title: title(),
      url: url(),
      text: text(),
    });
    if (!validation.ok) {
      props.onStatus(validation.message);
      return;
    }

    if (pending()) return;
    setPending(true);
    try {
      const result = await runWriteAction({
        client: props.client,
        op: "submit",
        payload: validation.value,
        deepLinkUrl: hnSubmitUrl(),
        openExternal,
      });
      props.onStatus(result.message);
      if (result.kind === "ok") {
        setTitle("");
        setUrl("");
        setText("");
        props.onClose?.();
      }
    } finally {
      setPending(false);
    }
  };

  return (
    <form
      class="submit-form"
      aria-label="Submit story"
      onSubmit={(e) => {
        e.preventDefault();
        void submit();
      }}
    >
      <label>
        title
        <input
          class="submit-field"
          type="text"
          value={title()}
          disabled={pending()}
          onInput={(e) => setTitle(e.currentTarget.value)}
        />
      </label>
      <label>
        url
        <input
          class="submit-field"
          type="url"
          value={url()}
          disabled={pending()}
          onInput={(e) => setUrl(e.currentTarget.value)}
        />
      </label>
      <label>
        text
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
