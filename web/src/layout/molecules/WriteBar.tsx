import { createSignal, onCleanup, onMount, Show } from "solid-js";
import { createHnWriteClient, probeWriteSession, writeSessionLabel, type WriteSessionState } from "../../hnWrite/client";
import { runWriteAction } from "../../hnWrite/actions";
import { detectTransport } from "../../hnWrite/browserTransport";
import { hnItemUrl } from "../../hnWrite/deepLinks";
import { SubmitForm } from "./SubmitForm";
import { ReplyForm } from "./ReplyForm";
import "../write-bar.css";

function openExternal(url: string) {
  window.open(url, "_blank", "noopener,noreferrer");
}

export function WriteBar(props: {
  itemId: number;
  onStatus: (message: string) => void;
  onSession?: (state: WriteSessionState) => void;
}) {
  const client = createHnWriteClient(detectTransport());
  const [pending, setPending] = createSignal(false);
  const [submitOpen, setSubmitOpen] = createSignal(false);
  const [replyOpen, setReplyOpen] = createSignal(false);
  const [sessionLabel, setSessionLabel] = createSignal<string | null>(null);

  const refreshSession = () => {
    void probeWriteSession(client).then((state) => {
      setSessionLabel(writeSessionLabel(state));
      props.onSession?.(state);
    });
  };

  onMount(() => {
    refreshSession();
    const onFocus = () => {
      if (!client.available) return;
      refreshSession();
    };
    window.addEventListener("focus", onFocus);
    onCleanup(() => window.removeEventListener("focus", onFocus));
  });

  const act = async (
    op: "upvote" | "unvote",
    payload: Record<string, unknown>,
    deepLinkUrl: string,
  ) => {
    if (pending()) return;
    setPending(true);
    try {
      const result = await runWriteAction({
        client,
        op,
        payload,
        deepLinkUrl,
        openExternal,
      });
      props.onStatus(result.message);
    } finally {
      setPending(false);
    }
  };

  const openOnHn = () => {
    const url = hnItemUrl(props.itemId);
    openExternal(url);
    props.onStatus("Opening on Hacker News");
  };

  return (
    <>
      <Show when={sessionLabel()}>
        {(label) => <p class="write-status muted">{label()}</p>}
      </Show>
      <div class="write-bar" aria-label="Write actions">
        <button
          type="button"
          class="write-act"
          disabled={pending()}
          onClick={() => act("upvote", { itemId: props.itemId }, hnItemUrl(props.itemId))}
        >
          upvote
        </button>
        <button
          type="button"
          class="write-act"
          disabled={pending()}
          onClick={() => act("unvote", { itemId: props.itemId }, hnItemUrl(props.itemId))}
        >
          unvote
        </button>
        <button
          type="button"
          class="write-act"
          disabled={pending()}
          onClick={() => setReplyOpen((open) => !open)}
        >
          {replyOpen() ? "hide reply" : "reply"}
        </button>
        <button type="button" class="write-act" disabled={pending()} onClick={openOnHn}>
          open on HN
        </button>
        <button
          type="button"
          class="write-act"
          disabled={pending()}
          onClick={() => setSubmitOpen((open) => !open)}
        >
          {submitOpen() ? "hide submit" : "submit"}
        </button>
      </div>
      <Show when={replyOpen()}>
        <ReplyForm
          parentId={props.itemId}
          client={client}
          onStatus={props.onStatus}
          onClose={() => setReplyOpen(false)}
        />
      </Show>
      <Show when={submitOpen()}>
        <SubmitForm
          client={client}
          onStatus={props.onStatus}
          onClose={() => setSubmitOpen(false)}
        />
      </Show>
    </>
  );
}
