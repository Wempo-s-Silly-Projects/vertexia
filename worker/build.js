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

// Builds what the Worker needs into worker/build: the Go site as WebAssembly,
// Go's own JavaScript glue, the page templates, the public files and the
// source of the last commit, which the AGPL says visitors must be able to get.
import { execFileSync } from "node:child_process";
import { copyFileSync, cpSync, mkdirSync, readFileSync, readdirSync, rmSync, statSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("..", import.meta.url));
const out = join(root, "worker/build");
const run = (args, env = {}) => execFileSync("go", args, { cwd: root, encoding: "utf8", env: { ...process.env, ...env } });
const list = (dir) => readdirSync(join(root, dir), { recursive: true, withFileTypes: true })
  .filter((entry) => entry.isFile())
  .map((entry) => join(entry.parentPath, entry.name).slice(root.length));

// The source visitors can download is the last commit, so a deploy has to be it.
if (process.argv.includes("--committed") && execFileSync("git", ["status", "--porcelain"], { cwd: root, encoding: "utf8" })) {
  throw new Error("commit your changes first: visitors must be able to download exactly what runs");
}

// Blanks in [CAPITALS] are for the family to fill in before anyone can read them.
for (const page of ["TOS.md", "PP.md"]) {
  const blank = readFileSync(join(root, page), "utf8").match(/\[[A-Z][A-Z ,]+\]/);
  if (blank && process.argv.includes("--committed")) throw new Error(`${page} still has a blank to fill in: ${blank[0]}`);
}

rmSync(out, { recursive: true, force: true });
mkdirSync(join(out, "public"), { recursive: true });
for (const dir of ["static", "assets"]) cpSync(join(root, dir), join(out, "public", dir), { recursive: true });
const files = ["static", "assets"].flatMap(list).map((path) => [path, statSync(join(root, path)).size]);
writeFileSync(join(out, "files.json"), JSON.stringify(Object.fromEntries(files)));
writeFileSync(join(out, "views.json"), JSON.stringify(Object.fromEntries(list("views").map((path) => [path, readFileSync(join(root, path), "utf8")]))));
copyFileSync(join(run(["env", "GOROOT"]).trim(), "lib/wasm/wasm_exec.js"), join(out, "wasm_exec.js"));
run(["build", "-trimpath", "-ldflags=-s -w", "-o", join(out, "vertexia.wasm"), "."], { GOOS: "js", GOARCH: "wasm" });
execFileSync("git", ["archive", "--prefix=vertexia/", "-o", join(out, "public/source.tar.gz"), "HEAD"], { cwd: root });
console.log(`vertexia.wasm: ${(statSync(join(out, "vertexia.wasm")).size / 2 ** 20).toFixed(1)} MiB, ${files.length} files`);
