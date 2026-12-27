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

// A Durable Object with a waiting timer can't sleep, and Go always has a few.
// So the timers only run while somebody is being answered: rest() puts them
// aside and wake() starts them again with whatever time they had left.
export class Timers {
  #waiting = new Map();
  #resting = false;
  #next = 1;

  constructor({ set = setTimeout, clear = clearTimeout, now = Date.now } = {}) {
    // Called without "this", or the runtime refuses them.
    this.startTimer = (run, ms) => set(run, ms);
    this.stopTimer = (timer) => clear(timer);
    this.now = () => now();
  }

  set(run, ms = 0) {
    const id = this.#next++;
    const entry = { run, due: this.now() + ms, timer: undefined };
    this.#waiting.set(id, entry);
    if (!this.#resting) this.#start(id, entry);
    return id;
  }

  clear(id) {
    const entry = this.#waiting.get(id);
    if (!entry) return;
    this.stopTimer(entry.timer);
    this.#waiting.delete(id);
  }

  rest() {
    this.#resting = true;
    for (const entry of this.#waiting.values()) this.stopTimer(entry.timer);
  }

  wake() {
    if (!this.#resting) return;
    this.#resting = false;
    for (const [id, entry] of this.#waiting) this.#start(id, entry);
  }

  #start(id, entry) {
    entry.timer = this.startTimer(() => {
      this.#waiting.delete(id);
      entry.run();
    }, Math.max(0, entry.due - this.now()));
  }
}
