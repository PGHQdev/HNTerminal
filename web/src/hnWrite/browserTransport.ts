import type { HnWriteTransport } from "./client";
import type { HnWriteRequest, HnWriteResponse } from "./protocol";

type RuntimeApi = {
  id?: string;
  sendMessage: (...args: unknown[]) => unknown;
};

type MessagingTarget =
  | { kind: "external"; extensionId: string }
  | { kind: "internal" };

function getRuntime(): RuntimeApi | null {
  const g = globalThis as {
    chrome?: { runtime?: RuntimeApi };
    browser?: { runtime?: RuntimeApi };
  };
  const runtime = g.browser?.runtime ?? g.chrome?.runtime;
  if (!runtime?.sendMessage) return null;
  return runtime;
}

function getLastErrorMessage(): string | undefined {
  const chrome = (globalThis as { chrome?: { runtime?: { lastError?: { message?: string } } } })
    .chrome;
  return chrome?.runtime?.lastError?.message;
}

function resolveMessagingTarget(runtime: RuntimeApi): MessagingTarget | null {
  // VITE_HN_WRITE_EXTENSION_ID: optional Chrome extension id for externally_connectable SPA messaging.
  const fromEnv = import.meta.env.VITE_HN_WRITE_EXTENSION_ID;
  if (typeof fromEnv === "string" && fromEnv.length > 0) {
    return { kind: "external", extensionId: fromEnv };
  }
  if (runtime.id) {
    return { kind: "internal" };
  }
  return null;
}

async function sendRuntimeMessage(
  runtime: RuntimeApi,
  target: MessagingTarget,
  message: HnWriteRequest,
): Promise<HnWriteResponse> {
  const args =
    target.kind === "external" ? [target.extensionId, message] : [message];

  const send = runtime.sendMessage.bind(runtime);
  let result: unknown;
  try {
    result = send(...args);
  } catch (err) {
    throw err instanceof Error ? err : new Error(String(err));
  }

  if (result && typeof (result as Promise<unknown>).then === "function") {
    const response = await (result as Promise<unknown>);
    const lastError = getLastErrorMessage();
    if (lastError) throw new Error(lastError);
    return response as HnWriteResponse;
  }

  return new Promise<HnWriteResponse>((resolve, reject) => {
    send(...args, (response: unknown) => {
      const lastError = getLastErrorMessage();
      if (lastError) {
        reject(new Error(lastError));
        return;
      }
      resolve(response as HnWriteResponse);
    });
  });
}

export function createBrowserTransport(
  runtime: RuntimeApi,
  target: MessagingTarget,
): HnWriteTransport {
  return (req) => sendRuntimeMessage(runtime, target, req);
}

export function detectTransport(): HnWriteTransport | null {
  const runtime = getRuntime();
  if (!runtime) return null;

  const target = resolveMessagingTarget(runtime);
  if (!target) return null;

  return createBrowserTransport(runtime, target);
}
