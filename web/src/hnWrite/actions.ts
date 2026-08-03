import { trackWriteAction } from "../analytics";
import type { HnWriteErrorCode, HnWriteOp, HnWriteResponse } from "./protocol";
import { createHnWriteClient } from "./client";
import { hnLoginUrl } from "./deepLinks";
import { statusMessage } from "./statusCopy";

export type WriteActionResult =
  | { kind: "ok"; message: string; data?: unknown }
  | { kind: "deep_link"; url: string; message: string }
  | { kind: "login"; url: string; message: string }
  | { kind: "error"; message: string; code?: HnWriteErrorCode };

type WriteOp = Exclude<HnWriteOp, "ping" | "sessionStatus">;

async function invokeClient(
  client: ReturnType<typeof createHnWriteClient>,
  op: WriteOp,
  payload: Record<string, unknown>,
): Promise<HnWriteResponse> {
  switch (op) {
    case "upvote":
      return client.upvote(payload.itemId as number);
    case "unvote":
      return client.unvote(payload.itemId as number);
    case "reply":
      return client.reply(payload.parentId as number, payload.text as string);
    case "submit":
      return client.submit(payload as { title: string; url?: string; text?: string });
    case "editComment":
      return client.editComment(payload.itemId as number, payload.text as string);
    case "deleteComment":
      return client.deleteComment(payload.itemId as number);
  }
}

export async function runWriteAction(opts: {
  client: ReturnType<typeof createHnWriteClient>;
  op: WriteOp;
  payload: Record<string, unknown>;
  deepLinkUrl: string;
  openExternal: (url: string) => void;
}): Promise<WriteActionResult> {
  const { client, op, payload, deepLinkUrl, openExternal } = opts;

  if (!client.available) {
    openExternal(deepLinkUrl);
    trackWriteAction(op, false, "extension_missing");
    return {
      kind: "deep_link",
      url: deepLinkUrl,
      message: "Opening on Hacker News",
    };
  }

  let response = await invokeClient(client, op, payload);
  if (!response.ok && response.code === "network") {
    response = await invokeClient(client, op, payload);
  }

  if (response.ok) {
    trackWriteAction(op, true);
    return {
      kind: "ok",
      message: "Done — HN may take ~30s to show the change",
      data: response.data,
    };
  }

  const { code } = response;
  trackWriteAction(op, false, code);

  if (code === "not_logged_in") {
    const url = hnLoginUrl();
    openExternal(url);
    return { kind: "login", url, message: statusMessage(code) };
  }

  if (code === "csrf_missing" || code === "unsupported" || code === "network") {
    openExternal(deepLinkUrl);
    return {
      kind: "deep_link",
      url: deepLinkUrl,
      message: statusMessage(code),
    };
  }

  return {
    kind: "error",
    message: statusMessage(code, response.message),
    code,
  };
}
