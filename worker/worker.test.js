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

import assert from "node:assert/strict";
import { DatabaseSync } from "node:sqlite";
import { test } from "node:test";
import { promisify } from "node:util";
import { createFiles } from "./files.js";
import { Storage } from "./storage.js";
import { Timers } from "./timers.js";

const READ = 0;
const NEW = 1 | 64 | 512;
const ADD = 1 | 1024;
const text = new TextDecoder();
const bytes = (value) => new TextEncoder().encode(value);

// A Durable Object's storage, on Node's own SQLite.
function objectStorage() {
  const db = new DatabaseSync(":memory:");
  const sql = {
    exec(query, ...bindings) {
      if (!bindings.length && query.includes(";")) return db.exec(query);
      const statement = db.prepare(query);
      const columnNames = statement.columns().map((column) => column.name);
      const rows = columnNames.length ? statement.all(...bindings) : (statement.run(...bindings), []);
      return { columnNames, toArray: () => rows, raw: () => rows.map(Object.values)[Symbol.iterator]() };
    },
  };
  const transaction = async (run) => {
    db.exec("BEGIN");
    try {
      await run();
      db.exec("COMMIT");
    } catch (error) {
      db.exec("ROLLBACK");
      throw error;
    }
  };
  return { sql, transaction };
}

function disk() {
  const object = objectStorage();
  const storage = new Storage(object);
  const raw = createFiles({
    sql: object.sql,
    writeFile: (write) => storage.writeFile(write),
    siteFiles: { "static/a.txt": 5, "static/sub/b.txt": 1 },
    readSiteFile: async (path) => bytes(path === "static/a.txt" ? "first" : "b"),
    log() {},
  });
  const fs = Object.fromEntries(Object.entries(raw).filter(([, call]) => typeof call === "function").map(([name, call]) => [name, promisify(call)]));
  return {
    fs,
    storage,
    async read(path) {
      const fd = await fs.open(path, READ, 0);
      const { size } = await fs.fstat(fd);
      const buffer = new Uint8Array(size + 10);
      const count = await fs.read(fd, buffer, 0, buffer.length, null);
      await fs.close(fd);
      return text.decode(buffer.subarray(0, count));
    },
    async write(path, value, flags = NEW) {
      const fd = await fs.open(path, flags, 0o644);
      await fs.write(fd, bytes(value), 0, bytes(value).length, null);
      await fs.close(fd);
    },
  };
}

const missing = { code: "ENOENT" };

test("the site's own files can be read and listed", async () => {
  const { fs, read } = disk();
  assert.equal(await read("./static/a.txt"), "first");
  assert.deepEqual(await fs.readdir("static"), ["a.txt", "sub"]);
  assert.ok((await fs.stat("static/sub")).isDirectory());
  await assert.rejects(fs.open("static/none.txt", READ, 0), missing);
});

test("a written file can be read, added to, renamed and deleted", async () => {
  const { fs, read, write } = disk();
  await assert.rejects(write("static/new/c.txt", "x"), missing);
  await fs.mkdir("static/new", 0o755);
  await write("static/new/c.txt", "one");
  await write("static/new/c.txt", " two", ADD);
  await fs.rename("static/new", "static/moved");
  assert.equal(await read("static/moved/c.txt"), "one two");
  await assert.rejects(fs.stat("static/new"), missing);
  await assert.rejects(fs.rmdir("static/moved"), { code: "ENOTEMPTY" });
  await fs.unlink("static/moved/c.txt");
  await fs.rmdir("static/moved");
  assert.deepEqual(await fs.readdir("static"), ["a.txt", "sub"]);
});

test("a site file can be replaced and deleted", async () => {
  const { fs, read, write } = disk();
  await write("static/a.txt", "second");
  assert.equal(await read("static/a.txt"), "second");
  await fs.unlink("static/a.txt");
  await assert.rejects(fs.stat("static/a.txt"), missing);
  assert.deepEqual(await fs.readdir("static"), ["sub"]);
});

test("a file bigger than one part comes back whole", async () => {
  const { read, write } = disk();
  const value = "0123456789".repeat(250_000);
  await write("static/big.txt", value);
  assert.equal(await read("static/big.txt"), value);
});

test("paths can't leave the site's folder", async () => {
  const { read } = disk();
  assert.equal(await read("/../../static/a.txt"), "first");
});

test("a rollback undoes the database but keeps files", async () => {
  const { storage, read, write } = disk();
  storage.exec("CREATE TABLE t (n INTEGER)", []);
  await storage.begin();
  assert.equal(storage.exec("INSERT INTO t VALUES (?)", [1]).changes, 1);
  await write("static/kept.txt", "kept");
  await storage.rollback();
  assert.deepEqual(storage.exec("SELECT COUNT(*) FROM t", []).values, [0]);
  assert.equal(await read("static/kept.txt"), "kept");
  await storage.begin();
  storage.exec("INSERT INTO t VALUES (?)", [2]);
  await storage.commit();
  assert.deepEqual(storage.exec("SELECT n FROM t", []).values, [2]);
  assert.match(storage.exec("SELECT nope FROM t", []).error, /nope/);
});

test("timers stop while resting and keep their time", () => {
  let clock = 0;
  const running = new Map();
  let last = 0;
  const timers = new Timers({
    set: (run, ms) => (running.set((last += 1), { run, ms }), last),
    clear: (id) => running.delete(id),
    now: () => clock,
  });
  const rang = [];
  const fire = () => [...running].forEach(([id, { run }]) => (running.delete(id), run()));

  timers.set(() => rang.push("minute"), 60_000);
  timers.clear(timers.set(() => rang.push("cancelled"), 5));
  clock = 20_000;
  timers.rest();
  timers.set(() => rang.push("set while resting"), 1000);
  timers.clear(timers.set(() => rang.push("cancelled while resting"), 5));
  assert.equal(running.size, 0);

  clock = 30_000;
  timers.wake();
  timers.wake();
  assert.deepEqual([...running.values()].map(({ ms }) => ms), [30_000, 0]);
  fire();
  assert.deepEqual(rang, ["minute", "set while resting"]);
  timers.rest();
  timers.wake();
  assert.equal(running.size, 0);
});
