import type { HnWriteRequest, HnWriteResponse } from "./protocol";

export type HnWriteTransport = (req: HnWriteRequest) => Promise<HnWriteResponse>;

function newRequestId(): string {
  return crypto.randomUUID();
}

function send(
  transport: HnWriteTransport,
  op: HnWriteRequest["op"],
  payload?: Record<string, unknown>,
): Promise<HnWriteResponse> {
  return transport({ v: 1, requestId: newRequestId(), op, payload });
}

export function createHnWriteClient(transport: HnWriteTransport | null) {
  const available = transport !== null;

  const unavailable = (): Promise<HnWriteResponse> =>
    Promise.reject(new Error("HN write client unavailable"));

  const t = transport ?? unavailable;

  return {
    available,
    ping: () => send(t, "ping"),
    sessionStatus: () => send(t, "sessionStatus"),
    upvote: (itemId: number) => send(t, "upvote", { itemId }),
    unvote: (itemId: number) => send(t, "unvote", { itemId }),
    reply: (parentId: number, text: string) => send(t, "reply", { parentId, text }),
    submit: (input: { title: string; url?: string; text?: string }) =>
      send(t, "submit", input),
    editComment: (itemId: number, text: string) => send(t, "editComment", { itemId, text }),
    deleteComment: (itemId: number) => send(t, "deleteComment", { itemId }),
  };
}
