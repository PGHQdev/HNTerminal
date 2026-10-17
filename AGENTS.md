## Testing policy

- Do not add frontend tests unless very strictly needed to protect critical application logic; explain the concrete risk before making an exception.
- Prefer TypeScript checks, production builds, and direct browser verification for frontend changes. The frontend test suites were deliberately removed.
- Keep existing backend and extension security/write-operation tests. Add new tests only where critical controllers, models, libraries, utilities, or API responses justify them.

## Agent skills

### Issue tracker

Issues live as local markdown under `.scratch/<feature>/`. See `docs/agents/issue-tracker.md`.

### Triage labels

Default label vocabulary (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `CONTEXT.md` + `docs/adr/` at repo root. See `docs/agents/domain.md`.
