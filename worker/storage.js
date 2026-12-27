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

// The Durable Object's database, in the shape backend/database/database_js.go
// calls. Statements run at once; a transaction stays open until Go ends it.
const UNDO = Symbol("rollback");

export class Storage {
  #sql;
  #storage;
  #open = null;
  #replay = [];

  constructor(storage) {
    this.#storage = storage;
    this.#sql = storage.sql;
  }

  exec(query, bindings) {
    try {
      const cursor = this.#sql.exec(query, ...bindings);
      const columns = cursor.columnNames;
      const values = [];
      for (const row of cursor.raw()) values.push(...row);
      const [[lastID, changes]] = this.#sql.exec("SELECT last_insert_rowid(), changes()").raw();
      return { columns, values, lastID, changes };
    } catch (error) {
      return { error: error.message };
    }
  }

  begin() {
    this.#replay = [];
    return new Promise((started, failed) => {
      const transaction = {};
      transaction.ended = this.#storage.transaction(() => new Promise((commit, undo) => {
        this.#open = Object.assign(transaction, { commit, undo });
        started();
      }));
      transaction.ended.catch(failed);
    });
  }

  commit() {
    const { commit, ended } = this.#open;
    this.#open = null;
    commit();
    return ended;
  }

  async rollback() {
    const { undo, ended } = this.#open;
    this.#open = null;
    undo(UNDO);
    try {
      await ended;
    } catch (error) {
      if (error !== UNDO) throw error;
    }
    for (const write of this.#replay) write();
  }

  // Files share this database but aren't part of the site's transactions, so a
  // rollback must not take a file with it.
  writeFile(write) {
    write();
    if (this.#open) this.#replay.push(write);
  }
}
