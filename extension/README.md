# HNTerminal Write Extension

MV3 companion extension for in-app Hacker News writes from the HNTerminal SPA. Reuses the browser's existing `news.ycombinator.com` session cookies — no password UI, no credential relay to HNTerminal servers.

## Protocol (v1)

The SPA sends typed messages (`ping`, `sessionStatus`, `upvote`, `unvote`, `reply`, `submit`, `editComment`, `deleteComment`). The extension handles all v1 ops; responses never include cookies, CSRF tokens, or other secrets.

## Allowlist

Only allowlisted SPA origins may message the extension. Configured in `src/allowlist.ts` and mirrored in manifest `externally_connectable.matches`:

| Origin | Purpose |
|--------|---------|
| `http://localhost:5173/*` | Local Vite dev |
| `https://hnterminal.com/*` | Production HNTerminal |

Never use `*` for messaging allowlist.

## Host permissions

HN only: `https://news.ycombinator.com/*` plus `cookies` permission.

## Development

```bash
cd extension
bun install
bun test
bun run build          # → dist/chrome/ and dist/firefox/
bun run build:chrome   # → dist/chrome/
bun run build:firefox  # → dist/firefox/
```

Build output is gitignored (`extension/dist/`).

For Chromium external messaging, set `VITE_HN_WRITE_EXTENSION_ID` to the ID
shown for the installed extension on `chrome://extensions` before starting
or building the SPA. The value is baked into the frontend build; the final
store ID must be configured on the deploy host before publishing that build.
No store ID has been assigned here.

Write controls currently remain disabled by `WRITE_FEATURE_ENABLED` in
`web/src/hnWrite/client.ts`. Enable them only after the browser checks and
store release are complete. When enabled without a connected extension,
write actions fall back to native HN links.

Firefox's SPA messaging path still needs browser-specific validation; a
successful bundle build does not establish live write support. Keep store
submission gated on the browser sign-off below.

## Sideload (dogfood)

Use unsigned builds from `dist/` for manual testing before store submission. See [DOGSFOOD.md](./DOGSFOOD.md) for the full checklist.

### Chromium (Chrome, Edge, Brave)

1. `bun run build:chrome`
2. Open `chrome://extensions`
3. Enable **Developer mode**
4. **Load unpacked** → select `extension/dist/chrome`

### Firefox

1. `bun run build:firefox`
2. Open `about:debugging#/runtime/this-firefox`
3. **Load Temporary Add-on** → pick `extension/dist/firefox/manifest.json`

Temporary Firefox add-ons are removed on browser restart; reload after each dev session.

## Store listing (Chrome Web Store + Firefox AMO)

Production goal: publish to both stores after dogfood passes on Chromium and Firefox.

**Listing copy must include:**

- Companion for [HNTerminal](https://hnterminal.com) — enables in-app Hacker News writes from the SPA.
- Uses your existing Hacker News site session in this browser; you log in on `news.ycombinator.com`, not in HNTerminal.
- Does **not** send passwords, cookies, or session tokens to HNTerminal servers or the Go backend.

**Permissions justification (review):**

- `cookies` + `https://news.ycombinator.com/*` — read the HN session cookie and perform form POSTs the user initiates from HNTerminal.
- `externally_connectable` — accept typed write requests only from allowlisted HNTerminal origins (never `*`).

**Pre-submission:**

1. Confirm `src/allowlist.ts` and both manifests allow only local dev and `https://hnterminal.com`; configure the SPA's `VITE_HN_WRITE_EXTENSION_ID` for the release.
2. Bump `version` in `manifest.chrome.json` and `manifest.firefox.json`.
3. Run [DOGSFOOD.md](./DOGSFOOD.md) on both browsers.
4. Zip `dist/chrome/` (CWS) and `dist/firefox/` (AMO source upload).

## Security

- **No credential relay.** Cookies, CSRF tokens (`hmac`, `fnid`, `auth=`), and session state stay in the extension. They are never sent to the SPA, the Go backend, or any third party.
- **Origin allowlist.** Disallowed origins receive `forbidden` with no session or cookie data.
- **No password UI.** The extension does not collect or store HN credentials; users authenticate on `news.ycombinator.com`.
- **No content scripts on HN.** The extension is a background write adapter only; HNTerminal owns all write UI.
- **Serialized writes.** One in-flight mutating request at a time to avoid double-posts.
- **No secret logging.** Cookies and tokens are never logged.
