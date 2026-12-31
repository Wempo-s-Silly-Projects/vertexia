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

package handlers

import (
	"mime"
	"strings"

	"vertexia-frontend/backend/config"

	"github.com/gofiber/fiber/v3"
)

const (
	signupsClosedMessage  = "sign-ups are closed right now, but you can still look around!"
	uploadsClosedMessage  = "uploads are turned off here right now, so that file wasn't saved."
	messagesClosedMessage = "private messages are turned off here."
	forumMovedMessage     = "the forum is on another site now. use the Forum button to get there!"
)

// RefuseWhileClosed runs before every route, so a new sign-up or upload route
// is covered without having to remember a check of its own.
func RefuseWhileClosed(c fiber.Ctx) error {
	path := strings.TrimRight(strings.ToLower(c.Path()), "/")
	if !config.Global.AllowsMessages() && isMessagesPath(path) {
		return refuseClosed(c, messagesClosedMessage)
	}
	if forum := config.Global.ForumElsewhere(); forum != "" && isForumPath(path) {
		return leaveForForum(c, forum)
	}
	if c.Method() == fiber.MethodGet || c.Method() == fiber.MethodHead {
		return c.Next()
	}
	if path == "/register" && !config.Global.AllowsSignups() {
		return refuseClosed(c, signupsClosedMessage)
	}
	if !config.Global.AllowsUploads() && carriesFile(c) {
		return refuseClosed(c, uploadsClosedMessage)
	}
	return c.Next()
}

// isForumPath leaves out /forum/images, because the home feed shows them too.
func isForumPath(path string) bool {
	return path == "/forum" || (strings.HasPrefix(path, "/forum/") && !strings.HasPrefix(path, "/forum/images/"))
}

// leaveForForum shows the forum's own site to a reader and refuses a post,
// which would otherwise end up where nobody sees it. htmx can't follow a
// redirect to another site, so it's told to open the address itself.
func leaveForForum(c fiber.Ctx, forum string) error {
	if c.Method() != fiber.MethodGet && c.Method() != fiber.MethodHead {
		return refuseClosed(c, forumMovedMessage)
	}
	if c.Get("HX-Request") == "true" {
		c.Set("HX-Redirect", forum)
		return c.SendStatus(fiber.StatusOK)
	}
	return c.Redirect().Status(fiber.StatusFound).To(forum)
}

// isMessagesPath leaves out /ws/messages, which also carries friend requests.
func isMessagesPath(path string) bool {
	for _, base := range []string{"/messages", "/api/v1/messages"} {
		if path == base || strings.HasPrefix(path, base+"/") {
			return true
		}
	}
	return false
}

// carriesFile only lets through what it knows can't be a file.
func carriesFile(c fiber.Ctx) bool {
	contentType, _, err := mime.ParseMediaType(c.Get(fiber.HeaderContentType))
	if len(c.Request().Body()) == 0 {
		return false
	}
	switch {
	case err == nil && (contentType == fiber.MIMEApplicationForm || contentType == fiber.MIMEApplicationJSON):
		return false
	case err != nil || contentType != fiber.MIMEMultipartForm:
		return true
	}
	form, err := c.MultipartForm()
	if err != nil {
		return true
	}
	for _, files := range form.File {
		for _, file := range files {
			if file.Filename != "" || file.Size > 0 {
				return true
			}
		}
	}
	return false
}

func refuseClosed(c fiber.Ctx, message string) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Status(fiber.StatusForbidden)
	if strings.Contains(c.Get(fiber.HeaderAccept), fiber.MIMEApplicationJSON) || strings.HasPrefix(c.Path(), "/api/") {
		return c.JSON(fiber.Map{"error": message})
	}
	return c.SendString(message)
}
