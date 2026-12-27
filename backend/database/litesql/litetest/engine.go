// Package litetest runs litesql on an in-memory SQLite database, for tests only.
package litetest

import (
	"context"
	"database/sql"
	"testing"

	"modernc.org/sqlite"

	"vertexia-frontend/backend/database/litesql"
)

// objectLimits are what a Durable Object's database allows, by SQLite's limit
// numbers (https://developers.cloudflare.com/durable-objects/platform/limits/).
// Five SELECTs is only on the D1 page, but a Durable Object enforces it too.
var objectLimits = map[int]int{
	1: 100_000, // bytes in a statement
	2: 100,     // columns
	4: 5,       // SELECTs joined by UNION
	6: 32,      // arguments to a function
	8: 50,      // bytes in a LIKE pattern
	9: 100,     // bound values
}

// Engine records every statement that SQLite refuses.
type Engine struct {
	conn     *sql.Conn
	Failures []string
	Runs     int
	// Writes counts the rows changed.
	Writes int64
}

// Open returns the backend's database handle on a fresh copy of the schema.
func Open(t testing.TB) (*sql.DB, *Engine) {
	t.Helper()
	return open(t, func(conn *sql.Conn) error {
		_, err := conn.ExecContext(context.Background(), litesql.Schema)
		return err
	})
}

type image interface {
	Serialize() ([]byte, error)
	Deserialize([]byte) error
}

// Snapshot returns a copy of the whole database, for OpenSnapshot.
func (e *Engine) Snapshot() (data []byte, err error) {
	err = e.conn.Raw(func(c any) error {
		data, err = c.(image).Serialize()
		return err
	})
	return data, err
}

// OpenSnapshot is Open on a database that already has data in it.
func OpenSnapshot(t testing.TB, data []byte) (*sql.DB, *Engine) {
	t.Helper()
	return open(t, func(conn *sql.Conn) error {
		return conn.Raw(func(c any) error { return c.(image).Deserialize(data) })
	})
}

func open(t testing.TB, fill func(*sql.Conn) error) (*sql.DB, *Engine) {
	t.Helper()
	native, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { native.Close() })
	conn, err := native.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := fill(conn); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(context.Background(), "PRAGMA foreign_keys = ON"); err != nil {
		t.Fatal(err)
	}
	for limit, most := range objectLimits {
		if _, err := sqlite.Limit(conn, limit, most); err != nil {
			t.Fatal(err)
		}
	}
	engine := &Engine{conn: conn}
	db := litesql.Open(engine)
	t.Cleanup(func() { db.Close() })
	return db, engine
}

func (e *Engine) control(statement string) error {
	_, err := e.conn.ExecContext(context.Background(), statement)
	return err
}

func (e *Engine) Begin() error    { return e.control("BEGIN") }
func (e *Engine) Commit() error   { return e.control("COMMIT") }
func (e *Engine) Rollback() error { return e.control("ROLLBACK") }

func (e *Engine) Exec(query string, args []any) (litesql.Result, error) {
	e.Runs++
	result, err := e.exec(query, args)
	if err != nil {
		e.Failures = append(e.Failures, err.Error()+"\n    "+query)
	}
	return result, err
}

func (e *Engine) exec(query string, args []any) (litesql.Result, error) {
	ctx := context.Background()
	var result litesql.Result
	// A Durable Object only has JavaScript numbers, so whole numbers go in as floats.
	bindings := make([]any, len(args))
	for i, arg := range args {
		if n, ok := arg.(int64); ok && n == int64(float64(n)) {
			arg = float64(n)
		}
		bindings[i] = arg
	}
	rows, err := e.conn.QueryContext(ctx, query, bindings...)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	if result.Columns, err = rows.Columns(); err != nil {
		return result, err
	}
	for rows.Next() {
		values := make([]any, len(result.Columns))
		dest := make([]any, len(values))
		for i := range values {
			dest[i] = &values[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return result, err
		}
		result.Rows = append(result.Rows, values)
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	rows.Close()
	err = e.conn.QueryRowContext(ctx, "SELECT last_insert_rowid(), changes()").Scan(&result.LastID, &result.Changes)
	if len(result.Columns) == 0 {
		e.Writes += result.Changes
	}
	return result, err
}
