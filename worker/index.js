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

import { DurableObject } from "cloudflare:workers";
import "./build/wasm_exec.js";
import wasm from "./build/vertexia.wasm";
import siteFiles from "./build/files.json";
import views from "./build/views.json";
import { createFiles } from "./files.js";
import { Live, liveKind } from "./live.js";
import { Storage } from "./storage.js";
import { Timers } from "./timers.js";

const BOOT_TRIES = 400;
const BOOT_WAIT_MS = 25;
// How long background work gets after the last answer before the site rests.
const REST_AFTER_MS = 1000;
// How often closed accounts are looked for (accountErasureInterval in Go).
const ERASE_EVERY_MS = 60 * 60 * 1000;
// Settings the Go program reads from its environment (backend/config/config.go).
const SETTINGS = [
  "ALTCHA_HMAC_KEY", "REGISTRATION_IP_SALT", "GAMESERVER_API_KEY", "VERTEXIA_BASE_URL", "SESSION_SECURE", "SESSION_SAMESITE", "SIGNUPS_OPEN", "UPLOADS_OPEN", "MESSAGES_OPEN", "FORUM_URL",
  "SITELOCK_ENABLED", "SITELOCK_PASSWORD",
];

const { setTimeout: startTimer, clearTimeout: stopTimer } = globalThis;
const sleep = (ms) => new Promise((resolve) => startTimer(resolve, ms));

// Go's glue looks these two up by name each time it needs a timer.
let timers;

// Sleeping throws the Site object away but often keeps this file's memory, so
// the program lives out here and the next Site picks it up where it was.
let home; // the Site object that is awake now
let program; // { id, send, clean }
const storageNow = {
  sql: { exec: (...query) => home.ctx.storage.sql.exec(...query) },
  transaction: (run) => home.ctx.storage.transaction(run),
};
const live = new Live(() => home.ctx);
globalThis.vertexiaLive = live;
globalThis.setTimeout = (run, ms) => timers.set(run, ms);
globalThis.clearTimeout = (id) => timers.clear(id);

// The whole site: the Go program, its database and its files, in one object.
export class Site extends DurableObject {
  #answering = 0;
  #restTimer;

  constructor(ctx, env) {
    super(ctx, env);
    home = this;
    // Only a program that stopped cleanly, with nothing run elsewhere since,
    // still agrees with the database.
    if (!program?.clean || program.id !== ctx.storage.kv.get("program")) program = undefined;
  }

  #start() {
    const started = { id: crypto.randomUUID(), clean: false };
    this.ctx.storage.kv.put("program", started.id);
    this.ctx.waitUntil(this.#planErasing());
    const stop = () => {
      if (program === started) program = undefined;
    };
    started.send = this.#boot(stop).catch((error) => {
      stop();
      throw error;
    });
    return started;
  }

  async #planErasing() {
    if (await this.ctx.storage.getAlarm() === null) await this.ctx.storage.setAlarm(Date.now() + ERASE_EVERY_MS);
  }

  async #boot(stop) {
    timers = new Timers({ set: startTimer, clear: stopTimer });
    globalThis.vertexiaFetch = undefined;
    const storage = new Storage(storageNow);
    const encoder = new TextEncoder();
    const templates = new Map(Object.entries(views).map(([path, text]) => [path, encoder.encode(text)]));
    globalThis.vertexiaStorage = storage;
    globalThis.fs = createFiles({
      sql: storageNow.sql,
      writeFile: (write) => storage.writeFile(write),
      siteFiles: { ...siteFiles, ...Object.fromEntries([...templates].map(([path, bytes]) => [path, bytes.length])) },
      readSiteFile: async (path) => {
        if (templates.has(path)) return templates.get(path);
        const answer = await home.env.ASSETS.fetch("https://assets/" + path.split("/").map(encodeURIComponent).join("/"));
        if (!answer.ok) throw new Error(`asset ${path}: ${answer.status}`);
        return new Uint8Array(await answer.arrayBuffer());
      },
      log: (text) => console.log(text),
    });
    const go = new Go();
    go.argv = ["vertexia"];
    go.env = {
      GOGC: "50", GOMEMLIMIT: "40MiB", RUN_WITH_DATABASE: "true", GSM_ENABLED: "false", TRUST_PROXY: "true",
      PROXY_HEADER: "CF-Connecting-IP", TRUSTED_PROXIES: "127.0.0.1",
    };
    for (const name of SETTINGS) if (this.env[name]) go.env[name] = String(this.env[name]);
    const instance = await WebAssembly.instantiate(wasm, go.importObject);
    let exited = false;
    go.run(instance).finally(() => {
      exited = true;
      stop();
    });
    let failure = new Error("the site did not start");
    for (let attempt = 0; attempt < BOOT_TRIES && !exited; attempt += 1) {
      try {
        await globalThis.vertexiaFetch("GET", "http://localhost/favicon.ico", [], null);
        return globalThis.vertexiaFetch;
      } catch (error) {
        failure = error;
      }
      await sleep(BOOT_WAIT_MS);
    }
    throw failure;
  }

  fetch(request) {
    return this.#awake((send) => this.#answer(send, request));
  }

  async webSocketMessage(socket, message) {
    const member = live.member(socket);
    // Only the feed listens to what members send, and only to text.
    if (member.kind !== "feed" || typeof message !== "string") return member.close();
    await this.#awake(() => globalThis.vertexiaMessage(member, message));
  }

  async alarm() {
    await this.ctx.storage.setAlarm(Date.now() + ERASE_EVERY_MS);
    await this.#awake(() => globalThis.vertexiaErase());
  }

  async #awake(work) {
    this.#answering += 1;
    stopTimer(this.#restTimer);
    program ??= this.#start();
    program.clean = false;
    timers.wake();
    try {
      return await work(await program.send);
    } finally {
      this.#answering -= 1;
      if (!this.#answering) this.#restTimer = startTimer(() => this.#rest(), REST_AFTER_MS);
    }
  }

  #rest() {
    timers.rest();
    if (program) program.clean = true;
  }

  async #answer(send, request) {
    const url = new URL(request.url);
    const body = request.body ? new Uint8Array(await request.arrayBuffer()) : null;
    const headers = [...request.headers, ["Host", url.host]];
    const kind = liveKind(request);
    if (kind) headers.push(["Connection", "Upgrade"]);
    const answer = await send(request.method, "http://localhost" + url.pathname + url.search, headers, body);
    if (kind && answer.status === 200) {
      const [client, server] = Object.values(new WebSocketPair());
      live.open(server, kind, JSON.parse(new TextDecoder().decode(answer.body)));
      return new Response(null, { status: 101, webSocket: client });
    }
    const out = new Headers();
    for (const [name, value] of answer.headers) out.append(name, value);
    out.delete("Content-Length");
    const empty = [101, 204, 205, 304].includes(answer.status) || request.method === "HEAD";
    return new Response(empty ? null : answer.body, { status: answer.status, headers: out });
  }
}

export default {
  fetch: (request, env) => env.SITE.getByName("vertexia").fetch(request),
};
