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


// The live feed and message connections. Cloudflare keeps them open while the
// site sleeps, so who is behind each one is written on the connection itself.
const PATHS = { "/ws/feed": "feed", "/ws/messages": "messages" };

export function liveKind(request) {
  return request.headers.get("Upgrade")?.toLowerCase() === "websocket" ? PATHS[new URL(request.url).pathname] : undefined;
}

export class Live {
  #object;

  // object() is the Durable Object's ctx right now: it changes with every sleep.
  constructor(object) {
    this.#object = object;
  }

  open(socket, kind, { userID, username = "" }) {
    this.#object().acceptWebSocket(socket, [kind, `${kind}:${userID}`]);
    socket.serializeAttachment({ kind, userID, username });
    // The page fetches its counts on the first "update".
    if (kind === "messages") socket.send("update");
  }

  // What the Go program sees (backend/handlers/live_js.go).
  list(tag) {
    return this.#object().getWebSockets(tag).map((socket) => this.member(socket));
  }

  member(socket) {
    return {
      ...socket.deserializeAttachment(),
      send(text) {
        try {
          socket.send(text);
          return true;
        } catch {
          return false; // they left a moment ago
        }
      },
      close() {
        try {
          socket.close(1008, "closed by the site");
        } catch {
          // Already gone, which is what we wanted.
        }
      },
    };
  }
}
