import type { HnWriteRequest, HnWriteResponse } from "./protocol";

// Write actions depend on the HNWrite browser extension, which isn't published
// yet. Gate all write-facing UI behind this flag; flip to true when the
// extension ships.
export const WRITE_FEATURE_ENABLED = false;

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

export type HnWriteClient = ReturnType<typeof createHnWriteClient>;

export type WriteSessionState =
  | { kind: "no_extension" }
  | { kind: "not_logged_in" }
  | { kind: "connected"; username: string };

export function writeSessionLabel(state: WriteSessionState): string {
  switch (state.kind) {
    case "connected":
      return `HN writes: connected as ${state.username}`;
    case "no_extension":
      return "Install extension for in-app writes";
    case "not_logged_in":
      return "Log in on Hacker News";
  }
}

export async function probeWriteSession(client: HnWriteClient): Promise<WriteSessionState> {
  if (!client.available) return { kind: "no_extension" };

  try {
    const ping = await client.ping();
    if (!ping.ok) return { kind: "no_extension" };

    const session = await client.sessionStatus();
    if (!session.ok) {
      if (session.code === "not_logged_in") return { kind: "not_logged_in" };
      return { kind: "no_extension" };
    }

    const data = session.data as { username?: string } | undefined;
    if (data?.username) return { kind: "connected", username: data.username };
    return { kind: "not_logged_in" };
  } catch {
    return { kind: "no_extension" };
  }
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
