package config

import "testing"

func TestSiteLockStaysShutWithoutAPassword(t *testing.T) {
	if !(&Config{SiteLockEnabled: true}).IsSiteLockActive() {
		t.Error("a lock with no password set lets everyone in")
	}
	if (&Config{SiteLockPassword: "x"}).IsSiteLockActive() {
		t.Error("the lock is on although nobody turned it on")
	}
}
