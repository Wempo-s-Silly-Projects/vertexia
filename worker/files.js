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

// The files the Go program sees. The ones that come with the site are read
// from the Worker's assets; everything it writes goes into the database.
const PART_BYTES = 1024 * 1024;
const S_IFDIR = 0o040755;
const S_IFREG = 0o100644;
const constants = {
  O_RDONLY: 0, O_WRONLY: 1, O_RDWR: 2, O_CREAT: 64, O_EXCL: 128, O_TRUNC: 512, O_APPEND: 1024, O_DIRECTORY: 65536,
};

const fail = (code) => Object.assign(new Error(code), { code });

function clean(path) {
  const out = [];
  for (const part of String(path).split("/")) {
    if (part === "..") out.pop();
    else if (part && part !== ".") out.push(part);
  }
  return out.join("/");
}

const parentOf = (path) => path.slice(0, Math.max(path.lastIndexOf("/"), 0));

// siteFiles: { "static/a.png": size, ... }; readSiteFile(path) -> Uint8Array.
export function createFiles({ sql, writeFile, siteFiles, readSiteFile, log }) {
  sql.exec(`CREATE TABLE IF NOT EXISTS disk_files (path TEXT PRIMARY KEY, kind TEXT NOT NULL, size INTEGER NOT NULL, changed INTEGER NOT NULL);
    CREATE TABLE IF NOT EXISTS disk_parts (path TEXT NOT NULL, part INTEGER NOT NULL, data BLOB NOT NULL, PRIMARY KEY (path, part)) WITHOUT ROWID`);

  const site = new Map(Object.entries(siteFiles).map(([path, size]) => [path, { kind: "file", size, changed: 0 }]));
  for (const path of [...site.keys(), "logs/x", "public/x", "tmp/x"]) {
    for (let dir = parentOf(path); !site.has(dir); dir = parentOf(dir)) site.set(dir, { kind: "dir", size: 0, changed: 0 });
  }

  const find = (path) => {
    const [saved] = sql.exec("SELECT kind, size, changed FROM disk_files WHERE path = ?", path).toArray();
    const entry = saved || site.get(path);
    if (!entry || entry.kind === "gone") throw fail("ENOENT");
    return { ...entry, saved: Boolean(saved) };
  };
  const exists = (path) => {
    try {
      return find(path);
    } catch {
      return null;
    }
  };
  const needDir = (path) => {
    if (find(path).kind !== "dir") throw fail("ENOTDIR");
  };
  const children = (path) => {
    const start = path ? path + "/" : "";
    const names = new Set();
    const saved = sql.exec("SELECT path FROM disk_files WHERE path >= ? AND path < ?", start, start ? path + "0" : "\u{10ffff}").toArray();
    for (const candidate of [...site.keys(), ...saved.map((row) => row.path)]) {
      if (candidate && candidate.startsWith(start) && exists(candidate)) names.add(candidate.slice(start.length).split("/")[0]);
    }
    return [...names].filter(Boolean).sort();
  };

  const record = (path, kind, size) =>
    sql.exec("INSERT OR REPLACE INTO disk_files (path, kind, size, changed) VALUES (?, ?, ?, ?)", path, kind, size, Date.now());
  const save = (path, bytes) => writeFile(() => {
    record(path, "file", bytes.length);
    sql.exec("DELETE FROM disk_parts WHERE path = ?", path);
    for (let at = 0; at < bytes.length; at += PART_BYTES) {
      sql.exec("INSERT INTO disk_parts (path, part, data) VALUES (?, ?, ?)", path, at / PART_BYTES, bytes.slice(at, at + PART_BYTES));
    }
  });
  const remove = (path) => writeFile(() => {
    sql.exec("DELETE FROM disk_parts WHERE path = ?", path);
    if (site.has(path)) record(path, "gone", 0);
    else sql.exec("DELETE FROM disk_files WHERE path = ?", path);
  });
  const load = async (path) => {
    const entry = find(path);
    if (!entry.saved) return readSiteFile(path);
    const bytes = new Uint8Array(entry.size);
    let at = 0;
    for (const [data] of sql.exec("SELECT data FROM disk_parts WHERE path = ? ORDER BY part", path).raw()) {
      bytes.set(new Uint8Array(data), at);
      at += data.byteLength;
    }
    return bytes;
  };

  const stats = ({ kind, size, changed }) => ({
    dev: 0, ino: 0, mode: kind === "dir" ? S_IFDIR : S_IFREG, nlink: 1, uid: 0, gid: 0, rdev: 0, size, blksize: 4096,
    blocks: Math.ceil(size / 512), atimeMs: changed, mtimeMs: changed, ctimeMs: changed, isDirectory: () => kind === "dir",
  });

  const open = new Map();
  let nextFd = 100;
  const handle = (fd) => open.get(fd) || (() => { throw fail("EBADF"); })();
  const resize = (file, size) => {
    const bytes = new Uint8Array(size);
    bytes.set(file.bytes.subarray(0, size));
    file.bytes = bytes;
    file.dirty = true;
  };
  const flush = (file) => {
    if (file.dirty && !file.removed) save(file.path, file.bytes);
    file.dirty = false;
  };

  const calls = {
    async open(name, flags) {
      const path = clean(name);
      const found = exists(path);
      if (!found && !(flags & constants.O_CREAT)) throw fail("ENOENT");
      if (found && flags & constants.O_EXCL && flags & constants.O_CREAT) throw fail("EEXIST");
      const writable = Boolean(flags & (constants.O_WRONLY | constants.O_RDWR));
      const file = { path, kind: found?.kind || "file", changed: found?.changed || Date.now(), at: 0, bytes: new Uint8Array(0), dirty: false };
      if (file.kind === "dir") {
        if (writable) throw fail("EISDIR");
      } else if (!found) {
        needDir(parentOf(path));
        save(path, file.bytes);
      } else if (writable && flags & constants.O_TRUNC) {
        file.dirty = true;
      } else {
        // Read when first needed, so opening a file to look at its size is free.
        file.pending = found.size;
      }
      file.append = Boolean(flags & constants.O_APPEND);
      open.set(nextFd, file);
      return nextFd++;
    },
    async read(fd, buffer, offset, length, position) {
      const file = handle(fd);
      await ready(file);
      const from = position ?? file.at;
      const chunk = file.bytes.subarray(from, from + length);
      buffer.set(chunk, offset);
      if (position === null) file.at += chunk.length;
      return chunk.length;
    },
    async write(fd, buffer, offset, length, position) {
      const chunk = buffer.slice(offset, offset + length);
      if (fd === 1 || fd === 2) return fs.writeSync(fd, chunk);
      const file = handle(fd);
      await ready(file);
      const from = position ?? (file.append ? file.bytes.length : file.at);
      if (from + length > file.bytes.length) resize(file, from + length);
      file.bytes.set(chunk, from);
      file.dirty = true;
      if (position === null) file.at = from + length;
      return length;
    },
    async close(fd) {
      const file = handle(fd);
      open.delete(fd);
      flush(file);
    },
    fsync: async (fd) => flush(handle(fd)),
    async ftruncate(fd, size) {
      const file = handle(fd);
      await ready(file);
      resize(file, size);
    },
    async truncate(name, size) {
      const path = clean(name);
      const file = { path, bytes: await load(path) };
      resize(file, size);
      flush(file);
    },
    async fstat(fd) {
      const file = handle(fd);
      return stats({ kind: file.kind, size: file.pending ?? file.bytes.length, changed: file.changed });
    },
    stat: async (name) => stats(find(clean(name))),
    lstat: async (name) => stats(find(clean(name))),
    async readdir(name) {
      const path = clean(name);
      needDir(path);
      return children(path);
    },
    async mkdir(name) {
      const path = clean(name);
      if (exists(path)) throw fail("EEXIST");
      needDir(parentOf(path));
      writeFile(() => record(path, "dir", 0));
    },
    async rmdir(name) {
      const path = clean(name);
      needDir(path);
      if (children(path).length) throw fail("ENOTEMPTY");
      remove(path);
    },
    async unlink(name) {
      const path = clean(name);
      if (find(path).kind === "dir") throw fail("EISDIR");
      for (const file of open.values()) if (file.path === path) file.removed = true;
      remove(path);
    },
    async rename(from, to) {
      const [source, target] = [clean(from), clean(to)];
      needDir(parentOf(target));
      const { kind } = find(source);
      if (kind === "dir") {
        if (exists(target)) throw fail("EEXIST");
        writeFile(() => record(target, "dir", 0));
        for (const child of children(source)) await calls.rename(source + "/" + child, target + "/" + child);
      } else {
        save(target, await load(source));
      }
      if (source !== target) remove(source);
    },
    chmod: async (name) => void find(clean(name)),
    utimes: async (name) => void find(clean(name)),
    fchmod: async () => {},
    chown: async () => {},
    fchown: async () => {},
    lchown: async () => {},
  };

  async function ready(file) {
    if (file.kind === "dir") throw fail("EISDIR");
    if (file.pending === undefined) return;
    file.loading ??= load(file.path);
    const bytes = await file.loading;
    if (file.pending === undefined) return;
    file.bytes = bytes;
    file.pending = undefined;
  }

  // Go passes a callback as the last argument.
  const fs = { constants };
  for (const [name, call] of Object.entries(calls)) {
    fs[name] = (...args) => {
      const done = args.pop();
      call(...args).then((result) => done(null, result), done);
    };
  }
  let line = "";
  const decoder = new TextDecoder();
  fs.writeSync = (_fd, bytes) => {
    const lines = (line + decoder.decode(bytes, { stream: true })).split("\n");
    line = lines.pop();
    for (const text of lines) log(text);
    return bytes.length;
  };
  return fs;
}
