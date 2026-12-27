package litesql_test

import (
	"strings"
	"testing"

	"vertexia-frontend/backend/database/litesql/litetest"
)

func TestLongListsAndSearchesFitTheDatabase(t *testing.T) {
	db, _ := litetest.Open(t)
	name := strings.Repeat("é", 40)
	if _, err := db.Exec(addUser, name); err != nil {
		t.Fatal(err)
	}
	var found int
	args := []any{"x", "%" + name + "%"}
	for id := range 250 {
		args = append(args, id+1)
	}
	query := "SELECT COUNT(*) FROM users WHERE '?''' <> ? AND username LIKE ? AND id IN (?" + strings.Repeat(", ?", 249) + ")"
	if err := db.QueryRow(query, args...).Scan(&found); err != nil {
		t.Fatal(err)
	}
	if found != 1 {
		t.Errorf("found %d users, want 1", found)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM users WHERE username LIKE ? ESCAPE '!'", "%"+strings.Repeat("!_", 40)+"%").Scan(&found); err != nil || found != 0 {
		t.Errorf("escaped search: found %d, %v", found, err)
	}
}
