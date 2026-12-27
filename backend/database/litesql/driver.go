package litesql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

const (
	duplicateEntry = 1062
	noSuchTable    = 1146
	stampLayout    = "2006-01-02 15:04:05.000000"
)

// Result is what an Engine returns for one statement. Values are nil, int64,
// float64, string or []byte.
type Result struct {
	Columns []string
	Rows    [][]any
	LastID  int64
	Changes int64
}

// Engine runs SQLite statements. Calls never overlap.
type Engine interface {
	Exec(query string, args []any) (Result, error)
	Begin() error
	Commit() error
	Rollback() error
}

// Open returns a database handle that accepts the backend's MySQL statements.
func Open(engine Engine) *sql.DB {
	c := &connector{engine: engine, turn: make(chan struct{}, 1)}
	c.turn <- struct{}{}
	return sql.OpenDB(c)
}

type connector struct {
	engine Engine
	// turn holds one permit: a transaction keeps it until it ends, so nothing
	// else can write into the middle of it.
	turn chan struct{}
}

func (c *connector) Connect(context.Context) (driver.Conn, error) { return &conn{connector: c}, nil }
func (c *connector) Driver() driver.Driver                        { return c }
func (c *connector) Open(string) (driver.Conn, error) {
	return nil, errors.New("litesql: use litesql.Open")
}

func (c *connector) take(ctx context.Context) error {
	select {
	case <-c.turn:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *connector) give() { c.turn <- struct{}{} }

type conn struct {
	*connector
	inTx bool
}

func (c *conn) Prepare(query string) (driver.Stmt, error) { return &stmt{c, query}, nil }
func (c *conn) Close() error                              { return nil }
func (c *conn) Begin() (driver.Tx, error)                 { return c.BeginTx(context.Background(), driver.TxOptions{}) }

func (c *conn) BeginTx(ctx context.Context, _ driver.TxOptions) (driver.Tx, error) {
	if err := c.take(ctx); err != nil {
		return nil, err
	}
	if err := c.engine.Begin(); err != nil {
		c.give()
		return nil, err
	}
	c.inTx = true
	return tx{c}, nil
}

type tx struct{ c *conn }

func (t tx) Commit() error   { return t.end(t.c.engine.Commit) }
func (t tx) Rollback() error { return t.end(t.c.engine.Rollback) }

func (t tx) end(finish func() error) error {
	defer t.c.give()
	t.c.inTx = false
	return finish()
}

func (c *conn) run(ctx context.Context, query string, args []driver.NamedValue) (Result, error) {
	statement, err := Translate(query)
	if err != nil {
		return Result{}, err
	}
	if len(args) != len(statement.Args) {
		return Result{}, fmt.Errorf("litesql: got %d arguments, want %d", len(args), len(statement.Args))
	}
	values := make([]any, len(args))
	for i, original := range statement.Args {
		values[i] = bindValue(args[original].Value)
	}
	if !c.inTx {
		if err := c.take(ctx); err != nil {
			return Result{}, err
		}
		defer c.give()
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	text, values := fitLimits(statement.SQL, values)
	result, err := c.engine.Exec(text, values)
	return result, mysqlError(err)
}

func (c *conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	result, err := c.run(ctx, query, args)
	if err != nil {
		return nil, err
	}
	return &rows{result: result}, nil
}

func (c *conn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	result, err := c.run(ctx, query, args)
	if err != nil {
		return nil, err
	}
	if len(result.Rows) == 1 && len(result.Rows[0]) == 1 {
		if id, ok := result.Rows[0][0].(int64); ok {
			result.LastID = id
		}
	}
	return execResult{result}, nil
}

type execResult struct{ Result }

func (r execResult) LastInsertId() (int64, error) { return r.LastID, nil }
func (r execResult) RowsAffected() (int64, error) { return r.Changes, nil }

type stmt struct {
	c     *conn
	query string
}

func (s *stmt) Close() error  { return nil }
func (s *stmt) NumInput() int { return -1 }
func (s *stmt) Exec(args []driver.Value) (driver.Result, error) {
	return s.c.ExecContext(context.Background(), s.query, named(args))
}
func (s *stmt) Query(args []driver.Value) (driver.Rows, error) {
	return s.c.QueryContext(context.Background(), s.query, named(args))
}

func named(args []driver.Value) []driver.NamedValue {
	out := make([]driver.NamedValue, len(args))
	for i, value := range args {
		out[i] = driver.NamedValue{Ordinal: i + 1, Value: value}
	}
	return out
}

type rows struct {
	result Result
	index  int
}

func (r *rows) Columns() []string { return r.result.Columns }
func (r *rows) Close() error      { return nil }

func (r *rows) Next(dest []driver.Value) error {
	if r.index >= len(r.result.Rows) {
		return io.EOF
	}
	for i, value := range r.result.Rows[r.index] {
		dest[i] = scanValue(r.result.Columns[i], value)
	}
	r.index++
	return nil
}

func bindValue(value any) any {
	switch v := value.(type) {
	case bool:
		if v {
			return int64(1)
		}
		return int64(0)
	case time.Time:
		return v.UTC().Format(stampLayout)
	case string:
		if isStamp(v) {
			return canonicalStamp(v)
		}
	}
	return value
}

// timeColumns are the DATETIME columns of schema.sql. Only these, and computed
// values, become time.Time; text a member typed is never touched.
var timeColumns = map[string]bool{
	"created_at": true, "updated_at": true, "reviewed_at": true, "closed_at": true, "expires_at": true,
	"creation_date": true, "creationdate": true, "createdat": true, "updatedat": true, "editedat": true,
	"edit_date": true, "editdate": true, "date": true, "joined_at": true, "last_online": true,
	"last_sent_at": true, "redeemed_at": true, "completed_at": true, "released_at": true,
}

func scanValue(column string, value any) any {
	switch v := value.(type) {
	case string:
		if isStamp(v) && (timeColumns[column] || strings.ContainsAny(column, "( ")) {
			if parsed, err := time.ParseInLocation(stampLayout, canonicalStamp(v), time.UTC); err == nil {
				return parsed
			}
		}
	case float64:
		// The Durable Object API has one number type, so whole numbers arrive as floats.
		if v == math.Trunc(v) && math.Abs(v) < 1<<53 {
			return int64(v)
		}
	}
	return value
}

func mysqlError(err error) error {
	if err == nil {
		return nil
	}
	message := err.Error()
	switch {
	case strings.Contains(message, "UNIQUE constraint failed"):
		return &mysql.MySQLError{Number: duplicateEntry, Message: message}
	case strings.Contains(message, "no such table"):
		return &mysql.MySQLError{Number: noSuchTable, Message: message}
	}
	return err
}
