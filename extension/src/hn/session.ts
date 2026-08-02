import browser from "webextension-polyfill";
import type { HnWriteRequest, HnWriteResponse } from "../protocol";
import { parseUsernameFromCookieValue } from "./cookieParse";

const HN_ORIGIN = "https://news.ycombinator.com";

export { parseUsernameFromCookieValue } from "./cookieParse";

export async function getSessionStatus(
  req: HnWriteRequest,
): Promise<HnWriteResponse> {
  const base = { v: 1 as const, requestId: req.requestId };

  const cookie = await browser.cookies.get({
    url: HN_ORIGIN,
    name: "user",
  });

  const username = parseUsernameFromCookieValue(cookie?.value);
  if (!username) {
    return { ...base, ok: false, code: "not_logged_in" };
  }

  return {
    ...base,
    ok: true,
    data: { loggedIn: true, username },
  };
}
