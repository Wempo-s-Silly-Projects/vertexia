// Copyright 2026 ItsWempo
//
// This file is part of Wempo's Vertexia instance.
//
// Wempo's Vertexia instance is free software: you can redistribute it and/or modify it
// under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful, but
// WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the
// GNU Affero General Public License along with this program.  If not,
// see <https://www.gnu.org/licenses/>.
// SPDX-License-Identifier: AGPL-3.0-or-later
// SPDX-FileCopyrightText: 2026 ItsWempo

// Walks through a running local copy as two made-up members. Never point it at
// the real site: it creates accounts. Usage: node check.js http://127.0.0.1:8799
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";

const site = process.argv[2] || "http://127.0.0.1:8799";
assert.equal(new URL(site).hostname, "127.0.0.1", "local copies only");
const picture = readFileSync(new URL("../static/useful/icons/pen.png", import.meta.url));

function solve({ algorithm, challenge, salt, signature }) {
  for (let number = 1; ; number += 1) {
    if (createHash("sha256").update(salt + number).digest("hex") === challenge) {
      return btoa(JSON.stringify({ algorithm, challenge, number, salt, signature }));
    }
  }
}

// A copy with the site lock on needs SITELOCK_PASSWORD in the environment.
const lock = process.env.SITELOCK_PASSWORD;

function visitor() {
  const cookies = new Map();
  const cookie = () => [...cookies].map((pair) => pair.join("=")).join("; ");
  const go = async (path, form, accept = "text/html") => {
    const answer = await fetch(site + path, {
      method: form ? "POST" : "GET",
      body: form,
      redirect: "manual",
      signal: AbortSignal.timeout(15000),
      headers: { Cookie: cookie(), Accept: accept, Origin: site },
    });
    for (const cookie of answer.headers.getSetCookie()) {
      const [name, value] = cookie.split(";")[0].split("=");
      cookies.set(name, value);
    }
    const body = Buffer.from(await answer.arrayBuffer());
    return { status: answer.status, type: answer.headers.get("Content-Type"), location: answer.headers.get("Location"), body, text: body.toString() };
  };
  // Opens a live connection. next() is the first message that matches.
  go.listen = async (path, origin = site) => {
    const socket = new WebSocket(site.replace("http", "ws") + path, { headers: { Cookie: cookie(), Origin: origin } });
    const heard = [];
    const waiting = new Set();
    socket.onmessage = ({ data }) => {
      heard.push(data);
      for (const check of waiting) check();
    };
    await new Promise((resolve, reject) => {
      socket.onopen = resolve;
      setTimeout(() => reject(new Error("the live connection never opened")), 5000).unref();
      socket.onerror = () => reject(new Error("the live connection was refused"));
    });
    const next = (matches) => new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        waiting.delete(check);
        reject(new Error(`heard only ${JSON.stringify(heard).slice(0, 300)}`));
      }, 5000);
      const check = () => {
        const found = heard.find(matches);
        if (!found) return;
        clearTimeout(timer);
        waiting.delete(check);
        resolve(found);
      };
      waiting.add(check);
      check();
    });
    return { next, heard, send: (value) => socket.send(JSON.stringify(value)), close: () => socket.close() };
  };
  return go;
}

const form = (fields) => new URLSearchParams(fields);
const upload = (fields) => {
  const data = new FormData();
  for (const [name, value] of Object.entries(fields)) {
    if (Buffer.isBuffer(value)) data.append(name, new Blob([value], { type: "image/png" }), "picture.png");
    else data.append(name, value);
  }
  return data;
};

const visitorPage = async (path) => {
  const go = visitor();
  if (lock) await go("/sitelock", form({ password: lock }));
  return (await go(path)).text;
};

const failures = [];
let stuck = 0;
async function step(name, run) {
  const start = Date.now();
  try {
    const note = await run();
    console.log(`ok   ${name} (${Date.now() - start} ms)${note ? " " + note : ""}`);
  } catch (error) {
    failures.push(name);
    if (error.name === "TimeoutError" && (stuck += 1) > 1) {
      console.log("The site has stopped answering.");
      process.exit(1);
    }
    console.log(`FAIL ${name}: ${error.message.slice(0, 400)}`);
  }
}
const expect = (answer, ...statuses) => assert.ok(statuses.includes(answer.status), `${answer.status} ${answer.location || ""} ${answer.text.replace(/<[^>]*>/g, " ").replace(/\s+/g, " ").slice(0, 300)}`);
const isPicture = (answer) => {
  expect(answer, 200);
  assert.match(answer.type, /^image\//);
  return `${answer.body.length} bytes`;
};

const tag = Date.now().toString(36).slice(-5);
if (lock) {
  await step("the site lock", async () => {
    const stranger = visitor();
    for (const path of ["/", "/users", "/play", "/register", "/api/v1/feed", "/altcha"]) assert.equal((await stranger(path)).location, "/sitelock", path);
    await assert.rejects(stranger.listen("/ws/feed"));
    assert.match((await stranger("/sitelock")).text, /Wempo's own copy/);
    for (const password of ["", "wrong"]) assert.equal((await stranger("/sitelock", form({ password }))).location, null);
    assert.equal((await stranger("/")).location, "/sitelock");
  });
}
const [one, two] = [`one${tag}`, `two${tag}`];
const password = "made-up-Passw0rd!";
const first = visitor();
const second = visitor();
const wrong = visitor();
if (lock) for (const go of [first, second, wrong]) await go("/sitelock", form({ password: lock }));
let id = 0;

for (const [go, username] of [[first, one], [second, two]]) {
  await step(`sign up ${username}`, async () => {
    const altcha = solve(JSON.parse((await go("/altcha")).text));
    const answer = await go("/register", form({
      username, displayname: username, email: `${username}@example.com`, password, password_confirm: password, age_confirmed: "1", terms_accepted: "1", altcha,
    }));
    expect(answer, 302, 303);
  });
}
await step("a wrong password is refused", async () => {
  const altcha = solve(JSON.parse((await wrong("/altcha")).text));
  const answer = await wrong("/login", form({ identifier: one, password: "nope-nope-nope", altcha }));
  expect(answer, 200, 401);
  assert.equal(answer.location, null);
});
await step("sign in again", async () => {
  const altcha = solve(JSON.parse((await wrong("/altcha")).text));
  expect(await wrong("/login", form({ identifier: one, password, altcha })), 302, 303);
});
await step("own profile", async () => {
  const answer = await first("/profile");
  expect(answer, 302, 303);
  id = Number(answer.location.match(/\d+/)?.[0]);
  expect(await first(answer.location), 200);
  return answer.location;
});
await step("post to the feed", async () => {
  expect(await first("/feed", form({ content: `hello ${tag}`, feed_type: "global" }), "application/json"), 201);
  const feed = await second("/api/v1/feed");
  expect(feed, 200);
  assert.ok(feed.text.includes(`hello ${tag}`), feed.text.slice(0, 300));
});
await step("follow and befriend", async () => {
  expect(await second(`/follow/${id}`, form({})), 200, 302, 303);
  expect(await second(`/friends/send/${id}`, form({})), 200, 302, 303);
  expect(await first(`/friends/accept/${id + 1}`, form({})), 200, 302, 303);
  assert.ok((await first(`/friends/${id}`)).text.includes(two));
});
await step("live connections need a member on this site", async () => {
  await assert.rejects(visitor().listen("/ws/feed"));
  await assert.rejects(visitor().listen("/ws/messages"));
  await assert.rejects(first.listen("/ws/feed", "https://example.com"));
});
await step("feed posts, replies and errors arrive live", async () => {
  const [mine, theirs] = [await first.listen("/ws/feed"), await second.listen("/ws/feed")];
  // Long enough for the site to fall asleep with both still connected.
  await new Promise((resolve) => setTimeout(resolve, 13000));
  mine.send({ type: "comment", feed_id: 999999, content: "nobody", feed_type: "worldwide", request_id: 7 });
  assert.match(await mine.next((data) => data.includes("comment_result")), /"error"/);
  expect(await second("/feed", form({ content: `live ${tag}`, feed_type: "worldwide" }), "application/json"), 201);
  const post = JSON.parse(await mine.next((data) => data.includes(`live ${tag}`)));
  mine.send({ type: "comment", feed_id: post.id, content: `reply ${tag}`, feed_type: "worldwide", request_id: 8 });
  assert.match(await theirs.next((data) => data.includes("new_comment")), new RegExp(`reply ${tag}`));
  assert.ok(!theirs.heard.some((data) => data.includes("comment_result")), "a private answer went to somebody else");
  mine.close();
  theirs.close();
});
await step("friend requests and counts arrive live", async () => {
  const [mine, theirs] = [await first.listen("/ws/messages"), await second.listen("/ws/messages")];
  await mine.next((data) => data === "update");
  expect(await second("/feed", form({ content: `again ${tag}`, feed_type: "worldwide" }), "application/json"), 201, 429);
  const post = JSON.parse((await second("/api/v1/feed")).text);
  const target = JSON.stringify(post).match(new RegExp(`"id":(\\d+)[^{}]*hello ${tag}`, "i"));
  assert.ok(target, "the first post is missing from the feed");
  const feed = await second.listen("/ws/feed");
  feed.send({ type: "comment", feed_id: Number(target[1]), content: `hey ${tag}`, feed_type: "worldwide", request_id: 9 });
  assert.match(await mine.next((data) => data.includes("feed_reply")), new RegExp(two));
  assert.ok(!theirs.heard.some((data) => data.includes("feed_reply")), "the notification went to the wrong member");
  for (const socket of [mine, theirs, feed]) socket.close();
});
await step("change the bio", async () => {
  expect(await first("/settings/bio", form({ bio: `about ${tag}` })), 200, 302, 303);
  assert.ok((await second(`/user/${id}`)).text.includes(`about ${tag}`));
});
await step("draw an avatar", async () => isPicture(await first(`/avatar/${id}`)));
await step("draw a headshot", async () => isPicture(await first(`/avatar/headshot/${id}`)));
await step("change a colour and draw again", async () => {
  expect(await first("/avatar/color", form({ part: "head", color: "#ff0000" })), 200, 302, 303);
  return isPicture(await first(`/avatar/${id}`));
});
await step("upload a banner picture", async () => {
  expect(await first("/settings/banner", upload({ type: "image", image: picture })), 200, 302, 303);
  assert.match((await first("/settings")).text, /pending|review/i);
});
await step("uploads have an age limit", async () => assert.match((await first("/create/assets", upload({ name: "pen", type: "image", file: picture }))).location, /days\+old/));
for (const path of ["/", "/home", "/users", "/clans", "/play", "/shop", "/currency", "/trades", "/avatar", "/create", "/create/assets", "/settings", "/friends", "/follows", "/redeem", "/tos", "/privacy", "/gifts/received", "/api/v1/navbar-counts", "/api/v1/shop/items", "/api/v1/avatar/inventory"]) {
  await step(`open ${path}`, async () => expect(await first(path), 200));
}
await step("the forum is on Wempo's Forum: the button goes there, old addresses lead there, and nobody can post here", async () => {
  const forum = "https://wempos-forum.com/c/vertexia-general";
  assert.equal((await first("/home")).text.split(`href="${forum}"`).length - 1, 2, "the button at the top and the one on a phone");
  for (const path of ["/forum", "/forum/t/1"]) assert.equal((await first(path)).location, forum);
  expect(await first("/forum/s/1/threads", form({ title: "hi", body: "hi" })), 403);
});
await step("private messages are off unless MESSAGES_OPEN is set", async () => {
  const open = Boolean(process.env.MESSAGES_OPEN);
  for (const path of ["/messages", `/messages/${id + 1}`, "/api/v1/messages/"]) expect(await first(path), open ? 200 : 403);
  assert.equal((await first("/")).text.includes('href="/messages"'), open);
  assert.equal((await first(`/user/${id + 1}`)).text.includes(`href="/messages/${id + 1}"`), open);
});
await step("the agreed pages, linked from every page", async () => {
  const [terms, privacy, home] = [await visitorPage("/tos"), await visitorPage("/privacy"), await visitorPage("/")];
  assert.match(terms, /id="5-reporting-a-problem"/);
  assert.match(terms, /at least 13 years old/);
  assert.match(privacy, /people aged 13 and over/);
  for (const page of [terms, privacy]) assert.ok(!/Italy|@vertexia\.xyz|14 years/.test(page), "wording from the official site is still there");
  assert.match(home, /href="\/tos#5-reporting-a-problem"/);
  const phoneMenu = home.match(/<details class="mobmore">[^]*?<\/details>/)[0];
  for (const link of ["/tos", "/privacy", "/tos#5-reporting-a-problem", "/source.tar.gz"]) assert.ok(phoneMenu.includes(`href="${link}"`), `phones have no ${link}`);
  assert.match(await visitorPage("/register"), /at least 13 years old/);
});
await step("the admin page is closed to members", async () => expect(await first("/admin"), 302, 303, 403, 404));
const csrfOn = (page) => page.text.match(/name="csrf" value="([^"]+)"/)?.[1];
await step("a new username needs the page's own token", async () => {
  const username = `new${tag}`;
  expect(await first("/settings/username", form({ username })), 403);
  assert.ok(!(await second(`/user/${id}`)).text.includes(username));
  const csrf = csrfOn(await first("/settings"));
  assert.ok(csrf, "the settings page has no token");
  expect(await first("/settings/username", form({ username, csrf })), 200, 302, 303);
  assert.ok((await second(`/user/${id}`)).text.includes(username));
});
await step("Studio signs in once, even if the site slept meanwhile", async () => {
  const send = async (path, body) => {
    const answer = await first(path, new Blob([JSON.stringify(body)], { type: "application/json" }), "application/json");
    return { ...answer, json: answer.text.startsWith("{") ? JSON.parse(answer.text) : null };
  };
  const callback = "http://127.0.0.1:49152/studio/callback";
  const verifier = "v".repeat(50);
  const code_challenge = createHash("sha256").update(verifier).digest("base64url");
  expect(await send("/api/v1/studio/start", { redirect_uri: "https://example.com/studio/callback", code_challenge }), 400);
  const started = await send("/api/v1/studio/start", { redirect_uri: callback, code_challenge });
  expect(started, 200);
  const { state } = started.json;
  const page = await first(`/studio/auth?state=${state}`);
  expect(page, 200);
  await new Promise((resolve) => setTimeout(resolve, 13000));
  expect(await first("/studio/auth/allow", form({ state })), 403);
  const allowed = await first("/studio/auth/allow", form({ state, csrf: csrfOn(page) }));
  expect(allowed, 303);
  assert.ok(allowed.location.startsWith(`${callback}?`), allowed.location);
  const code = new URL(allowed.location).searchParams.get("code");
  expect(await send("/api/v1/studio/exchange", { code, code_verifier: "w".repeat(50) }), 400);
  const signedIn = await send("/api/v1/studio/exchange", { code, code_verifier: verifier });
  expect(signedIn, 200);
  assert.equal(signedIn.json.uid, id);
  expect(await send("/api/v1/studio/exchange", { code, code_verifier: verifier }), 400);
});
await step("sign out", async () => {
  expect(await first("/logout"), 302, 303);
  expect(await first("/settings"), 302, 303, 401);
});
console.log(failures.length ? `${failures.length} failed` : "all passed");
process.exitCode = failures.length ? 1 : 0;
