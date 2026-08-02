import browser from "webextension-polyfill";
import { isAllowedSender } from "./allowlist";
import { hnGet, hnPost } from "./hn/fetch";
import { withWriteLock } from "./hn/mutex";
import { deleteComment } from "./hn/delete";
import { editComment } from "./hn/edit";
import { reply } from "./hn/reply";
import { getSessionStatus } from "./hn/session";
import { submit, SUBMIT_VALIDATION_MESSAGE } from "./hn/submit";
import { vote } from "./hn/vote";
import type { HnWriteRequest, HnWriteResponse } from "./protocol";

export const EXTENSION_VERSION = browser.runtime.getManifest().version;

function parseItemId(req: HnWriteRequest): number | null {
  const itemId = req.payload?.itemId;
  return typeof itemId === "number" && Number.isFinite(itemId) ? itemId : null;
}

function parseParentId(req: HnWriteRequest): number | null {
  const parentId = req.payload?.parentId;
  return typeof parentId === "number" && Number.isFinite(parentId) ? parentId : null;
}

function parseReplyText(req: HnWriteRequest): string | null {
  const text = req.payload?.text;
  return typeof text === "string" ? text : null;
}

function parseEditText(req: HnWriteRequest): string | null {
  const text = req.payload?.text;
  return typeof text === "string" ? text : null;
}

async function handleVote(
  req: HnWriteRequest,
  how: "up" | "un",
): Promise<HnWriteResponse> {
  const base = { v: 1 as const, requestId: req.requestId };
  const itemId = parseItemId(req);
  if (itemId === null) {
    return { ...base, ok: false, code: "unsupported" };
  }
  return vote(itemId, how, { get: hnGet, requestId: req.requestId });
}

async function handleReply(req: HnWriteRequest): Promise<HnWriteResponse> {
  const base = { v: 1 as const, requestId: req.requestId };
  const parentId = parseParentId(req);
  const text = parseReplyText(req);
  if (parentId === null || text === null) {
    return { ...base, ok: false, code: "unsupported" };
  }
  return reply(parentId, text, {
    get: hnGet,
    post: hnPost,
    requestId: req.requestId,
  });
}

function parseSubmitPayload(req: HnWriteRequest): {
  title: string;
  url?: string;
  text?: string;
} | null {
  const title = req.payload?.title;
  if (typeof title !== "string") return null;
  const url = req.payload?.url;
  const text = req.payload?.text;
  return {
    title,
    ...(typeof url === "string" ? { url } : {}),
    ...(typeof text === "string" ? { text } : {}),
  };
}

async function handleEditComment(req: HnWriteRequest): Promise<HnWriteResponse> {
  const base = { v: 1 as const, requestId: req.requestId };
  const itemId = parseItemId(req);
  const text = parseEditText(req);
  if (itemId === null || text === null) {
    return { ...base, ok: false, code: "unsupported" };
  }
  return editComment(itemId, text, {
    get: hnGet,
    post: hnPost,
    requestId: req.requestId,
  });
}

async function handleDeleteComment(req: HnWriteRequest): Promise<HnWriteResponse> {
  const base = { v: 1 as const, requestId: req.requestId };
  const itemId = parseItemId(req);
  if (itemId === null) {
    return { ...base, ok: false, code: "unsupported" };
  }
  return deleteComment(itemId, {
    get: hnGet,
    post: hnPost,
    requestId: req.requestId,
  });
}

async function handleSubmit(req: HnWriteRequest): Promise<HnWriteResponse> {
  const base = { v: 1 as const, requestId: req.requestId };
  const payload = parseSubmitPayload(req);
  if (payload === null) {
    return {
      ...base,
      ok: false,
      code: "unsupported",
      message: SUBMIT_VALIDATION_MESSAGE,
    };
  }
  return submit(payload, {
    get: hnGet,
    post: hnPost,
    requestId: req.requestId,
  });
}

export async function handleRequest(
  req: HnWriteRequest,
  senderOrigin: string | undefined,
): Promise<HnWriteResponse> {
  const base = { v: 1 as const, requestId: req.requestId };

  if (!senderOrigin || !isAllowedSender(senderOrigin)) {
    return { ...base, ok: false, code: "forbidden" };
  }

  if (req.v !== 1) {
    return { ...base, ok: false, code: "unsupported" };
  }

  switch (req.op) {
    case "ping":
      return {
        ...base,
        ok: true,
        data: { protocol: 1, extensionVersion: EXTENSION_VERSION },
      };
    case "sessionStatus":
      return getSessionStatus(req);
    case "upvote":
      return withWriteLock(() => handleVote(req, "up"));
    case "unvote":
      return withWriteLock(() => handleVote(req, "un"));
    case "reply":
      return withWriteLock(() => handleReply(req));
    case "submit":
      return withWriteLock(() => handleSubmit(req));
    case "editComment":
      return withWriteLock(() => handleEditComment(req));
    case "deleteComment":
      return withWriteLock(() => handleDeleteComment(req));
    default:
      return { ...base, ok: false, code: "unsupported" };
  }
}

function senderOriginFrom(
  sender: browser.Runtime.MessageSender,
): string | undefined {
  if (sender.url) {
    try {
      return new URL(sender.url).origin;
    } catch {
      return undefined;
    }
  }
  return undefined;
}

async function onMessage(
  message: unknown,
  sender: browser.Runtime.MessageSender,
): Promise<HnWriteResponse | undefined> {
  if (!message || typeof message !== "object") return undefined;
  const req = message as HnWriteRequest;
  if (typeof req.requestId !== "string" || typeof req.op !== "string") {
    return undefined;
  }
  return handleRequest(req, senderOriginFrom(sender));
}

browser.runtime.onMessageExternal.addListener(onMessage);
browser.runtime.onMessage.addListener(onMessage);
