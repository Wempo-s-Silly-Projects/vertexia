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
import program from "./build/vertexia.wasm";
import siteFiles from "./build/files.json";
import views from "./build/views.json";
import { createFiles } from "./files.js";
import { Storage } from "./storage.js";

const BOOT_TRIES = 400;
const BOOT_WAIT_MS = 25;
// Settings the Go program reads from its environment (backend/config/config.go).
const SETTINGS = [
  "ALTCHA_HMAC_KEY", "REGISTRATION_IP_SALT", "GAMESERVER_API_KEY", "VERTEXIA_BASE_URL", "SESSION_SECURE", "SESSION_SAMESITE", "SIGNUPS_OPEN", "UPLOADS_OPEN",
];

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

// The whole site: the Go program, its database and its files, in one object.
export class Site extends DurableObject {
  #running;

  async #boot() {
    const storage = new Storage(this.ctx.storage);
    const encoder = new TextEncoder();
    const templates = new Map(Object.entries(views).map(([path, text]) => [path, encoder.encode(text)]));
    globalThis.vertexiaStorage = storage;
    globalThis.fs = createFiles({
      sql: this.ctx.storage.sql,
      writeFile: (write) => storage.writeFile(write),
      siteFiles: { ...siteFiles, ...Object.fromEntries([...templates].map(([path, bytes]) => [path, bytes.length])) },
      readSiteFile: async (path) => {
        if (templates.has(path)) return templates.get(path);
        const answer = await this.env.ASSETS.fetch("https://assets/" + path.split("/").map(encodeURIComponent).join("/"));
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
    const instance = await WebAssembly.instantiate(program, go.importObject);
    let exited = false;
    go.run(instance).finally(() => {
      exited = true;
      this.#running = undefined;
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

  async fetch(request) {
    this.#running ??= this.#boot().catch((error) => {
      this.#running = undefined;
      throw error;
    });
    const send = await this.#running;
    const url = new URL(request.url);
    const body = request.body ? new Uint8Array(await request.arrayBuffer()) : null;
    const headers = [...request.headers, ["Host", url.host]];
    const answer = await send(request.method, "http://localhost" + url.pathname + url.search, headers, body);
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
