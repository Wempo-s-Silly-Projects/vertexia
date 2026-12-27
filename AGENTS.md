# Wempo's copy of Vertexia: rules for AI agents

- This is Wempo's own copy, not the official site. Keep the makers' credits,
  licence notices and the "own copy" label on every page. AGPL-3.0-or-later.
- **Cloudflare's free plan only.** One SQLite Durable Object runs the whole site.
- **pnpm/pnpx only.** Deploy only with `pnpm run deploy` in `worker/`, and only
  with Wempo's OK in his own words.
- Sign-ups and uploads stay off (`SIGNUPS_OPEN`, `UPLOADS_OPEN`) until a parent
  says yes. Terms and privacy wording needs a parent's and Wempo's yes.
- Our own code is plain JavaScript or Go, no TypeScript, and no innerHTML.
- Secrets are never printed or committed.
- Don't add a timer or an open web socket that runs while nobody visits: it
  keeps the object awake and uses up the free allowance the forum shares.
- MySQL queries are translated to SQLite in `backend/database/litesql`.
- Checks: `go test ./backend/...`, then in `worker/`: `pnpm test`,
  `pnpm run build`, `pnpm run dev` and `node check.js http://127.0.0.1:8787`
  (local only, it makes accounts).
