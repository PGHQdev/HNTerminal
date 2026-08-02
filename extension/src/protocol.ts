export type HnWriteOp =
  | "ping" | "sessionStatus"
  | "upvote" | "unvote" | "reply" | "submit"
  | "editComment" | "deleteComment";

export type HnWriteErrorCode =
  | "not_logged_in" | "forbidden" | "not_found"
  | "csrf_missing" | "rate_limited" | "network" | "unsupported";

export type HnWriteRequest = {
  v: 1;
  requestId: string;
  op: HnWriteOp;
  payload?: Record<string, unknown>;
};

export type HnWriteResponse = {
  v: 1;
  requestId: string;
  ok: boolean;
  code?: HnWriteErrorCode;
  data?: unknown;
  message?: string;
};
