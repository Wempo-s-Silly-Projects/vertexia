package litesql_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"

	"vertexia-frontend/backend/database/litesql/litetest"
)

const addUser = "INSERT INTO users (username, password) VALUES (?, 'x')"

func TestTimesSurviveTheRoundTrip(t *testing.T) {
	db, _ := litetest.Open(t)
	when := time.Date(2026, 3, 4, 5, 6, 7, 123456000, time.UTC)
	if _, err := db.Exec("INSERT INTO users (username, password, last_online) VALUES ('a', 'x', ?)", when); err != nil {
		t.Fatal(err)
	}
	var got time.Time
	var micros int64
	if err := db.QueryRow("SELECT last_online, TIMESTAMPDIFF(MICROSECOND, '1970-01-01', last_online) FROM users").Scan(&got, &micros); err != nil {
		t.Fatal(err)
	}
	if !got.Equal(when) || micros != when.UnixMicro() {
		t.Errorf("got %v and %d, want %v and %d", got, micros, when, when.UnixMicro())
	}
}

func TestTypedTextIsNeverTurnedIntoATime(t *testing.T) {
	db, _ := litetest.Open(t)
	if _, err := db.Exec("INSERT INTO users (username, password, description) VALUES ('a', 'x', ?)", "2026-03-04"); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := db.QueryRow("SELECT description FROM users").Scan(&got); err != nil || got != "2026-03-04" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestDateArithmetic(t *testing.T) {
	db, _ := litetest.Open(t)
	var past, future, recent bool
	err := db.QueryRow(`SELECT NOW() - INTERVAL 3 DAY < NOW(), DATE_ADD(UTC_TIMESTAMP(), INTERVAL ? HOUR) > UTC_TIMESTAMP(6),
		TIMESTAMPADD(MICROSECOND, ?, UTC_TIMESTAMP(6)) < UTC_TIMESTAMP(6)`, 2, -500000).Scan(&past, &future, &recent)
	if err != nil || !past || !future || !recent {
		t.Errorf("got %v %v %v, %v", past, future, recent, err)
	}
}

func TestDuplicateLooksLikeMySQL(t *testing.T) {
	db, _ := litetest.Open(t)
	if _, err := db.Exec(addUser, "Wempo"); err != nil {
		t.Fatal(err)
	}
	_, err := db.Exec(addUser, "wempo")
	var duplicate *mysql.MySQLError
	if !errors.As(err, &duplicate) || duplicate.Number != 1062 {
		t.Errorf("got %v, want MySQL error 1062 for the same name in other capitals", err)
	}
}

func TestRollbackUndoesEverything(t *testing.T) {
	db, _ := litetest.Open(t)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(addUser, "a"); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil || count != 0 {
		t.Errorf("got %d users, %v", count, err)
	}
}

func TestNothingRunsInsideAnotherTransaction(t *testing.T) {
	db, _ := litetest.Open(t)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := db.ExecContext(ctx, addUser, "outsider"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v, want the outside write to wait", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(addUser, "outsider"); err != nil {
		t.Errorf("after the commit: %v", err)
	}
}

func TestUpsertReportsTheExistingID(t *testing.T) {
	db, _ := litetest.Open(t)
	for _, name := range []string{"a", "b", "c"} {
		if _, err := db.Exec(addUser, name); err != nil {
			t.Fatal(err)
		}
	}
	const open = "INSERT INTO message_threads (user_low, user_high) VALUES (?, ?) ON DUPLICATE KEY UPDATE id = LAST_INSERT_ID(id)"
	ids := make([]int64, 0, 3)
	for _, high := range []int{2, 3, 2} {
		result, err := db.Exec(open, 1, high)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := result.LastInsertId()
		ids = append(ids, id)
	}
	if ids[0] != ids[2] || ids[0] == ids[1] {
		t.Errorf("got thread ids %v", ids)
	}
}
