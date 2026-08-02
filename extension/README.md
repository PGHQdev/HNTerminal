# HNTerminal Write Extension

MV3 companion extension for in-app Hacker News writes from the HNTerminal SPA. Reuses the browser's existing `news.ycombinator.com` session cookies — no password UI, no credential relay to HNTerminal servers.

## Protocol (v1)

The SPA sends typed messages (`ping`, `sessionStatus`, write ops). This task implements `ping` and `sessionStatus`; other ops return `unsupported` until later tasks land.

## Allowlist

Only allowlisted SPA origins may message the extension. Configured in `src/allowlist.ts` and mirrored in manifest `externally_connectable.matches`:

| Origin | Purpose |
|--------|---------|
| `http://localhost:5173/*` | Local Vite dev |
| `https://terminal.hnmax.app/*` | **Placeholder** — replace with your production HNTerminal origin before release |

Never use `*` for messaging allowlist.

## Host permissions

HN only: `https://news.ycombinator.com/*` plus `cookies` permission.

## Development

```bash
cd extension
bun install
bun test
bun run build:chrome   # → dist/chrome/
bun run build:firefox  # → dist/firefox/
```

## Sideload (dogfood)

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

## Security

- Cookies and CSRF tokens stay in the extension; never sent to the SPA or Go backend.
- Disallowed origins receive `forbidden` with no session/cookie data.
