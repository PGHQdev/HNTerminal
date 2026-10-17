# Dogfood checklist — HNTerminal Write Extension

Manual pre-store checklist. Run on **Chromium** (Chrome/Edge/Brave) and **Firefox** with a real HN account. CI does not hit live HN.

**Setup**

- [ ] `cd extension && bun run build`
- [ ] Sideload per [README.md](./README.md) (`dist/chrome` or `dist/firefox`)
- [ ] Chromium: set `VITE_HN_WRITE_EXTENSION_ID` to the installed extension ID before starting the SPA
- [ ] In the local dogfood checkout only, enable `WRITE_FEATURE_ENABLED` in `web/src/hnWrite/client.ts`; keep production gated until release sign-off
- [ ] HNTerminal SPA running (`cd web && bun run dev` → `http://localhost:5173`)
- [ ] Logged in on `news.ycombinator.com` in the same browser profile

Record browser + extension version on each run.
Firefox external messaging requires its own validation; a passing bundle build
does not prove that the SPA can reach the extension.

---

## With extension installed

### Ping / capability

- [ ] SPA loads without console errors from the write bridge
- [ ] Status chrome shows extension connected (not "install extension")
- [ ] `ping` returns `protocol: 1` and `extensionVersion` (devtools → extension background → no errors)

### Login / session

- [ ] With HN session present: status shows connected as `{username}`
- [ ] Log out of HN (`news.ycombinator.com`) → `sessionStatus` reports not logged in; write CTA offers login tab
- [ ] Log back in on HN, refocus SPA → session recovers (or refresh)

### Upvote / unvote

- [ ] Open a story you have not voted on → upvote succeeds; status shows lag copy (~30s)
- [ ] Unvote the same story → succeeds
- [ ] Vote marker updates locally (optimistic); thread refresh eventually reflects HN

### Reply

- [ ] Reply to a story from story header → comment appears on HN after lag
- [ ] Reply to a comment from comment node → succeeds

### Submit

- [ ] Submit link post (title + URL) → item appears on HN /newest
- [ ] Submit Ask/text post (title + text, no URL) → succeeds
- [ ] Validation: title-only or both URL and text → blocked in SPA before send

### Edit (own comment)

- [ ] On your own comment: Edit visible; on others' comments: Edit hidden
- [ ] Edit text → save → change visible on HN after lag

### Delete (own comment)

- [ ] On your own comment: Delete visible; on others' comments: Delete hidden
- [ ] Delete → confirm → comment removed on HN (or HN rule error surfaced clearly)

---

## Without extension (deep-link fallback)

Disable or remove the extension, reload SPA.

- [ ] Status chrome shows install-extension guidance (not "connected as …")
- [ ] Upvote → opens `https://news.ycombinator.com/item?id={id}`
- [ ] Reply → opens `https://news.ycombinator.com/reply?id={id}`
- [ ] Submit → opens `https://news.ycombinator.com/submit`
- [ ] Edit → opens `https://news.ycombinator.com/edit?id={id}`
- [ ] Delete → opens `https://news.ycombinator.com/delete-confirm?id={id}`

Same controls, same labels — only the implementation path changes.

---

## Sign-off

| Browser | Version | Date | Tester | Pass |
|---------|---------|------|--------|------|
| Chromium | | | | |
| Firefox | | | | |
