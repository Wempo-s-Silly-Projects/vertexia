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
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"vertexia-frontend/backend/config"

	"github.com/gofiber/fiber/v3"
)

func closedApp(t *testing.T, settings config.Config) *fiber.App {
	t.Helper()
	before := config.Global
	config.Global = &settings
	t.Cleanup(func() { config.Global = before })
	app := fiber.New()
	app.Use(RefuseWhileClosed)
	app.All("/*", func(c fiber.Ctx) error { return c.SendString("reached") })
	return app
}

func formWith(t *testing.T, fileName string) (string, *bytes.Buffer) {
	t.Helper()
	body := &bytes.Buffer{}
	form := multipart.NewWriter(body)
	if err := form.WriteField("title", "hi"); err != nil {
		t.Fatal(err)
	}
	part, err := form.CreateFormFile("some_field", fileName)
	if err != nil {
		t.Fatal(err)
	}
	if fileName != "" {
		_, _ = part.Write([]byte("picture"))
	}
	_ = form.Close()
	return form.FormDataContentType(), body
}

func TestRefuseWhileClosed(t *testing.T) {
	fileType, file := formWith(t, "a.png")
	emptyType, empty := formWith(t, "")
	open := config.Config{SignupsOpen: true, UploadsOpen: true}
	tests := []struct {
		name, method, path, contentType, body string
		settings                              config.Config
		status                                int
	}{
		{"sign-up", "POST", "/register", fiber.MIMEApplicationForm, url.Values{"username": {"a"}}.Encode(), config.Config{UploadsOpen: true}, 403},
		{"sign-up with a slash", "POST", "/register/", fiber.MIMEApplicationForm, "username=a", config.Config{UploadsOpen: true}, 403},
		{"sign-up in capitals", "POST", "/REGISTER", fiber.MIMEApplicationForm, "username=a", config.Config{UploadsOpen: true}, 403},
		{"sign-up page", "GET", "/register", "", "", config.Config{}, 200},
		{"sign-up while open", "POST", "/register", fiber.MIMEApplicationForm, "username=a", open, 200},
		{"file", "POST", "/anything", fileType, file.String(), config.Config{SignupsOpen: true}, 403},
		{"file with an odd content type", "POST", "/anything", strings.Replace(fileType, "multipart/form-data", "Multipart/Form-Data", 1), file.String(), config.Config{}, 403},
		{"form with an empty file box", "POST", "/anything", emptyType, empty.String(), config.Config{}, 200},
		{"map from Studio", "POST", "/api/v1/studio/games/3/vrtx", "application/octet-stream", "map", config.Config{}, 403},
		{"raw picture", "PUT", "/anything", "image/png", "picture", config.Config{}, 403},
		{"text form", "POST", "/anything", fiber.MIMEApplicationForm, "a=b", config.Config{}, 200},
		{"JSON", "POST", "/anything", fiber.MIMEApplicationJSON, `{"a":1}`, config.Config{}, 200},
		{"no body", "POST", "/anything", "", "", config.Config{}, 200},
		{"messages page", "GET", "/messages", "", "", open, 403},
		{"messages page in capitals", "GET", "/MESSAGES/3", "", "", open, 403},
		{"message list", "GET", "/api/v1/messages/", "", "", open, 403},
		{"sending a message", "POST", "/api/v1/messages/3", fiber.MIMEApplicationJSON, `{"body":"hi"}`, open, 403},
		{"friend and trade counts", "GET", "/ws/messages", "", "", open, 200},
		{"messages while open", "GET", "/messages/3", "", "", config.Config{MessagesOpen: true}, 200},
		{"file while open", "POST", "/anything", fileType, file.String(), open, 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if tt.contentType != "" {
				request.Header.Set("Content-Type", tt.contentType)
			}
			request.Header.Set("Accept", "application/json")
			answer, err := closedApp(t, tt.settings).Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer answer.Body.Close()
			if answer.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", answer.StatusCode, tt.status)
			}
		})
	}
}

func TestClosedUnlessSwitchedOn(t *testing.T) {
	before := config.Global
	t.Cleanup(func() { config.Global = before })
	for value, want := range map[string]bool{"": false, "nonsense": false, "false": false, "true": true} {
		t.Setenv("SIGNUPS_OPEN", value)
		t.Setenv("UPLOADS_OPEN", value)
		t.Setenv("MESSAGES_OPEN", value)
		settings, err := config.Load()
		if err != nil {
			t.Fatal(err)
		}
		if settings.SignupsOpen != want || settings.UploadsOpen != want || settings.MessagesOpen != want {
			t.Fatalf("%q: signups %t, uploads %t, messages %t, want %t", value, settings.SignupsOpen, settings.UploadsOpen, settings.MessagesOpen, want)
		}
	}
}

func TestForumLivesElsewhere(t *testing.T) {
	const forum = "https://forum.example/c/vertexia-general"
	away := config.Config{ForumURL: forum}
	tests := []struct {
		name, method, path string
		htmx               bool
		settings           config.Config
		status             int
		header             string
	}{
		{"front page", "GET", "/forum", false, away, 302, "Location"},
		{"front page in capitals with a slash", "GET", "/FORUM/", false, away, 302, "Location"},
		{"old thread", "GET", "/forum/t/3", false, away, 302, "Location"},
		{"a click htmx handles", "GET", "/forum", true, away, 200, "HX-Redirect"},
		{"new thread", "POST", "/forum/s/1/threads", false, away, 403, ""},
		{"new reply", "POST", "/forum/t/3/replies", false, away, 403, ""},
		{"picture, which the feed shows too", "GET", "/forum/images/3", false, away, 200, ""},
		{"another page", "GET", "/forums", false, away, 200, ""},
		{"its own forum", "GET", "/forum", false, config.Config{}, 200, ""},
		{"posting in its own forum", "POST", "/forum/t/3/replies", false, config.Config{}, 200, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, tt.path, nil)
			request.Header.Set("Accept", "application/json")
			if tt.htmx {
				request.Header.Set("HX-Request", "true")
			}
			answer, err := closedApp(t, tt.settings).Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer answer.Body.Close()
			if answer.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", answer.StatusCode, tt.status)
			}
			if tt.header != "" && answer.Header.Get(tt.header) != forum {
				t.Fatalf("%s = %q, want %q", tt.header, answer.Header.Get(tt.header), forum)
			}
		})
	}
}

func TestForumURLHasToBeAnHTTPSAddress(t *testing.T) {
	before := config.Global
	t.Cleanup(func() { config.Global = before })
	for value, good := range map[string]bool{"": true, "https://forum.example/c/a": true, "http://forum.example": false, "javascript:alert(1)": false, "forum.example": false, "https://": false} {
		t.Setenv("FORUM_URL", value)
		settings, err := config.Load()
		if (err == nil) != good {
			t.Fatalf("%q: error %v, want good = %t", value, err, good)
		}
		if good && settings.ForumURL != value {
			t.Fatalf("ForumURL = %q, want %q", settings.ForumURL, value)
		}
	}
}
