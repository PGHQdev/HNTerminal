import { afterEach, describe, expect, test } from "bun:test";
import type { HnWriteRequest, HnWriteResponse } from "../../src/hnWrite/protocol";
import { createHnWriteClient } from "../../src/hnWrite/client";
import {
  createBrowserTransport,
  detectTransport,
} from "../../src/hnWrite/browserTransport";

type RuntimeApi = {
  id?: string;
  sendMessage: (...args: unknown[]) => unknown;
};

function restoreGlobals(
  chrome: typeof globalThis.chrome | undefined,
  browser: typeof globalThis.browser | undefined,
) {
  (globalThis as { chrome?: typeof chrome }).chrome = chrome;
  (globalThis as { browser?: typeof browser }).browser = browser;
}

describe("detectTransport", () => {
  const originalChrome = globalThis.chrome;
  const originalBrowser = globalThis.browser;

  afterEach(() => {
    restoreGlobals(originalChrome, originalBrowser);
  });

  test("returns null when runtime.sendMessage is absent", () => {
    restoreGlobals(undefined, undefined);
    expect(detectTransport()).toBeNull();
  });

  test("returns null when sendMessage exists but no extension id or runtime.id", () => {
    const sendMessage = () => Promise.resolve({});
    restoreGlobals({ runtime: { sendMessage } } as typeof chrome, undefined);
    expect(detectTransport()).toBeNull();
  });

  test("returns transport for injected context via runtime.id", async () => {
    const response: HnWriteResponse = {
      v: 1,
      requestId: "req-1",
      ok: true,
      data: { protocol: 1, extensionVersion: "0.1.0" },
    };

    const sendMessage = (message: HnWriteRequest) => {
      expect(message.op).toBe("ping");
      return Promise.resolve({ ...response, requestId: message.requestId });
    };

    restoreGlobals(
      { runtime: { id: "ext-injected", sendMessage } } as typeof chrome,
      undefined,
    );

    const transport = detectTransport();
    expect(transport).not.toBeNull();

    const client = createHnWriteClient(transport);
    const result = await client.ping();
    expect(result.ok).toBe(true);
  });
});

describe("createBrowserTransport", () => {
  test("external messaging sends extension id first", async () => {
    const calls: unknown[][] = [];
    const runtime: RuntimeApi = {
      sendMessage: (...args: unknown[]) => {
        calls.push(args);
        const req = args[1] as HnWriteRequest;
        return Promise.resolve({
          v: 1,
          requestId: req.requestId,
          ok: true,
        } satisfies HnWriteResponse);
      },
    };

    const transport = createBrowserTransport(runtime, {
      kind: "external",
      extensionId: "abcdefghijklmnop",
    });
    const client = createHnWriteClient(transport);
    await client.sessionStatus();

    expect(calls[0]?.[0]).toBe("abcdefghijklmnop");
    expect((calls[0]?.[1] as HnWriteRequest).op).toBe("sessionStatus");
  });

  test("internal messaging omits extension id", async () => {
    const calls: unknown[][] = [];
    const runtime: RuntimeApi = {
      id: "ext-self",
      sendMessage: (...args: unknown[]) => {
        calls.push(args);
        const req = args[0] as HnWriteRequest;
        return Promise.resolve({
          v: 1,
          requestId: req.requestId,
          ok: true,
        } satisfies HnWriteResponse);
      },
    };

    const transport = createBrowserTransport(runtime, { kind: "internal" });
    const client = createHnWriteClient(transport);
    await client.ping();

    expect(calls[0]?.length).toBe(1);
    expect((calls[0]?.[0] as HnWriteRequest).op).toBe("ping");
  });
});
