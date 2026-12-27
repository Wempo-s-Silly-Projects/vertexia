package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"vertexia-frontend/backend/config"
)

func TestFeedLimit(t *testing.T) {
	limit, now := &feedLimit{}, time.Now()
	for range feedWSMaxPerSecond {
		if !limit.allow(now) {
			t.Fatal("refused a message within the limit")
		}
	}
	if limit.allow(now) || limit.violations != 1 {
		t.Error("allowed one message too many")
	}
	if !limit.allow(now.Add(time.Second)) {
		t.Error("the next second starts with a clean count")
	}
}

func TestALockWithNoPasswordRefusesEverything(t *testing.T) {
	old := config.Global
	config.Global = &config.Config{SiteLockEnabled: true}
	defer func() { config.Global = old }()
	app := fiber.New()
	app.Post("/sitelock", SiteLockPost)
	res, err := app.Test(httptest.NewRequest(http.MethodPost, "/sitelock", nil))
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode == http.StatusSeeOther || res.StatusCode == http.StatusFound {
		t.Errorf("an empty password opened the lock: %d to %q", res.StatusCode, res.Header.Get("Location"))
	}
}
