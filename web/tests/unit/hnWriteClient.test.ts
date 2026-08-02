import { describe, expect, test } from "bun:test";
import type { HnWriteRequest, HnWriteResponse } from "../../src/hnWrite/protocol";
import { createHnWriteClient } from "../../src/hnWrite/client";

describe("createHnWriteClient", () => {
  test("null transport → available false", () => {
    const client = createHnWriteClient(null);
    expect(client.available).toBe(false);
  });

  test("mock transport ping", async () => {
    const response: HnWriteResponse = {
      v: 1,
      requestId: "req-1",
      ok: true,
    };
    const transport = async (req: HnWriteRequest) => {
      expect(req.v).toBe(1);
      expect(req.op).toBe("ping");
      expect(req.requestId).toBeTruthy();
      return { ...response, requestId: req.requestId };
    };

    const client = createHnWriteClient(transport);
    expect(client.available).toBe(true);
    const result = await client.ping();
    expect(result.ok).toBe(true);
    expect(result.requestId).toBeTruthy();
  });

  test("mock transport upvote", async () => {
    const transport = async (req: HnWriteRequest) => {
      expect(req.op).toBe("upvote");
      expect(req.payload).toEqual({ itemId: 42 });
      return { v: 1, requestId: req.requestId, ok: true };
    };

    const client = createHnWriteClient(transport);
    const result = await client.upvote(42);
    expect(result.ok).toBe(true);
  });
});
