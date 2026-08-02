import browser from "webextension-polyfill";
import { isAllowedSender } from "./allowlist";
import { hnGet } from "./hn/fetch";
import { withWriteLock } from "./hn/mutex";
import { getSessionStatus } from "./hn/session";
import { vote } from "./hn/vote";
import type { HnWriteRequest, HnWriteResponse } from "./protocol";

export const EXTENSION_VERSION = browser.runtime.getManifest().version;

function parseItemId(req: HnWriteRequest): number | null {
  const itemId = req.payload?.itemId;
  return typeof itemId === "number" && Number.isFinite(itemId) ? itemId : null;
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
