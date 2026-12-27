//go:build js && wasm

package database

import (
	"errors"
	"fmt"
	"syscall/js"

	"vertexia-frontend/backend/config"
	"vertexia-frontend/backend/database/litesql"
)

const maxSafeInteger = 1<<53 - 1

// Connect opens the Durable Object's own SQLite database (worker/storage.js)
// and creates the tables the first time.
func Connect(cfg *config.Config) error {
	if !cfg.RunWithDatabase {
		return nil
	}
	engine := objectStorage{js.Global().Get("vertexiaStorage")}
	if engine.IsUndefined() {
		return errors.New("the Worker did not provide its storage")
	}
	if err := createTables(engine); err != nil {
		return err
	}
	DB = litesql.Open(engine)
	return nil
}

func createTables(engine litesql.Engine) error {
	found, err := engine.Exec("SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = 'users'", nil)
	if err != nil || len(found.Rows) > 0 {
		return err
	}
	if err := engine.Begin(); err != nil {
		return err
	}
	if _, err := engine.Exec(litesql.Schema, nil); err != nil {
		return errors.Join(fmt.Errorf("create tables: %w", err), engine.Rollback())
	}
	return engine.Commit()
}

type objectStorage struct{ js.Value }

func (s objectStorage) Begin() error    { return await(s.Call("begin")) }
func (s objectStorage) Commit() error   { return await(s.Call("commit")) }
func (s objectStorage) Rollback() error { return await(s.Call("rollback")) }

func (s objectStorage) Exec(query string, args []any) (litesql.Result, error) {
	bindings := make([]any, len(args))
	for i, arg := range args {
		bindings[i] = toJS(arg)
	}
	out := s.Call("exec", query, bindings)
	if failure := out.Get("error"); !failure.IsUndefined() {
		return litesql.Result{}, errors.New(failure.String())
	}
	names, values := out.Get("columns"), out.Get("values")
	result := litesql.Result{
		LastID:  int64(out.Get("lastID").Float()),
		Changes: int64(out.Get("changes").Float()),
		Columns: make([]string, names.Length()),
	}
	for i := range result.Columns {
		result.Columns[i] = names.Index(i).String()
	}
	width := len(result.Columns)
	for at, total := 0, values.Length(); at < total; at += width {
		row := make([]any, width)
		for i := range row {
			row[i] = fromJS(values.Index(at + i))
		}
		result.Rows = append(result.Rows, row)
	}
	return result, nil
}

func toJS(value any) any {
	switch v := value.(type) {
	case []byte:
		if v == nil {
			return nil
		}
		out := js.Global().Get("Uint8Array").New(len(v))
		js.CopyBytesToJS(out, v)
		return out
	case int64:
		if v > maxSafeInteger || v < -maxSafeInteger {
			// Too long for a JavaScript number. INTEGER columns turn it back.
			return fmt.Sprint(v)
		}
	}
	return value
}

func fromJS(value js.Value) any {
	switch value.Type() {
	case js.TypeNull, js.TypeUndefined:
		return nil
	case js.TypeNumber:
		return value.Float()
	case js.TypeString:
		return value.String()
	}
	bytes := js.Global().Get("Uint8Array").New(value)
	out := make([]byte, bytes.Length())
	js.CopyBytesToGo(out, bytes)
	return out
}

func await(promise js.Value) error {
	settled := make(chan error, 1)
	resolve := js.FuncOf(func(js.Value, []js.Value) any { settled <- nil; return nil })
	reject := js.FuncOf(func(_ js.Value, args []js.Value) any {
		settled <- errors.New(js.Global().Get("String").Invoke(args[0]).String())
		return nil
	})
	defer resolve.Release()
	defer reject.Release()
	promise.Call("then", resolve, reject)
	return <-settled
}
