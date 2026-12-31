# Wempo's copy of Vertexia

This is Wempo's own copy of the [Vertexia](https://github.com/VertexiaGame) website, not the official one. It runs on Cloudflare's free plan instead of a server.

What's different here:

- `worker/` runs the whole Go site as WebAssembly in one Durable Object.
- `backend/database/litesql` turns the site's MySQL queries into SQLite, and `schema.sql` in there has all the tables.
- Uploaded files are kept in the same database.
- Sign-ups and uploads are off unless `SIGNUPS_OPEN` and `UPLOADS_OPEN` are `true`.
- The forum is on Wempo's Forum: `FORUM_URL` is where the Forum button goes, and `/forum` leads there. Leave it out and the site uses its own forum again.
- `fauxgl/` is a changed copy, with a fix for a drawing loop that never ended on WebAssembly.
- The site lock is on. Its password is the Worker secret `SITELOCK_PASSWORD`, never a file in here. With no password set, nobody gets in.
- Cloudflare holds the live connections, so the site sleeps while people stay connected. It also wakes up every hour to erase closed accounts that are due.
- Joining games doesn't work: the game server is its own program, which a Worker can't run.

To run it you need Go and pnpm. In `worker/`: `pnpm install`, `pnpm run build`, `pnpm run dev`. Put `SITELOCK_ENABLED=false` in `worker/.dev.vars` to work without the lock.

Licensed under the AGPL, like the original. The original README follows.

---

# VERTIGO-Website

As the first surge of popularity hit our website, we knew PHP wasn't gonna cut it. Not because PHP is a bad language, but also because PHP is a bad language (especially raw PHP)... while I do know about Laravel and CakePHP and all these other frameworks, I also hate working with them. They definitely are good for somebody and something, but that somebody isn't me and that something we don't think is VERTEXIA... And, having prior experience (a lot, of prior experience) in GO and many VERTEXIA components being already built in GO, we thought: "why not just... rewrite it in GO?". This brought us here!

GO is very fast, and it is also very easy. Not only is GO very easy, but Fiber (the library we picked) is also very easy and perfect for VERTEXIA, since we are moving (sorta) from Express.JS (Fiber is quite similar to it).