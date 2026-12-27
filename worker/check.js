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

function visitor() {
  const cookies = new Map();
  return async (path, form, accept = "text/html") => {
    const answer = await fetch(site + path, {
      method: form ? "POST" : "GET",
      body: form,
      redirect: "manual",
      signal: AbortSignal.timeout(15000),
      headers: { Cookie: [...cookies].map((pair) => pair.join("=")).join("; "), Accept: accept, Origin: site },
    });
    for (const cookie of answer.headers.getSetCookie()) {
      const [name, value] = cookie.split(";")[0].split("=");
      cookies.set(name, value);
    }
    const body = Buffer.from(await answer.arrayBuffer());
    return { status: answer.status, type: answer.headers.get("Content-Type"), location: answer.headers.get("Location"), body, text: body.toString() };
  };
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
const [one, two] = [`one${tag}`, `two${tag}`];
const password = "made-up-Passw0rd!";
const first = visitor();
const second = visitor();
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
const wrong = visitor();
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
for (const path of ["/", "/home", "/users", "/forum", "/clans", "/play", "/shop", "/currency", "/trades", "/avatar", "/create", "/create/assets", "/settings", "/messages", "/friends", "/follows", "/redeem", "/tos", "/privacy", "/gifts/received", "/api/v1/navbar-counts", "/api/v1/messages/", "/api/v1/shop/items", "/api/v1/avatar/inventory"]) {
  await step(`open ${path}`, async () => expect(await first(path), 200));
}
await step("the admin page is closed to members", async () => expect(await first("/admin"), 302, 303, 403, 404));
await step("sign out", async () => {
  expect(await first("/logout"), 302, 303);
  expect(await first("/settings"), 302, 303, 401);
});
console.log(failures.length ? `${failures.length} failed` : "all passed");
process.exitCode = failures.length ? 1 : 0;
