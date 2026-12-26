package litesql_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"vertexia-frontend/backend/database/litesql"
	"vertexia-frontend/backend/database/litesql/litetest"
)

var startsSQL = regexp.MustCompile(`^\s*(SELECT|INSERT|UPDATE|DELETE|WITH)\s`)

// TestEverySQLStringRunsOnSQLite runs each complete SQL string in the backend,
// whether or not other tests reach the branch that uses it.
func TestEverySQLStringRunsOnSQLite(t *testing.T) {
	db, engine := litetest.Open(t)
	count, partial := 0, 0
	err := filepath.WalkDir("../..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.Contains(path, "litesql") {
			return nil
		}
		files := token.NewFileSet()
		file, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			return err
		}
		glued := map[ast.Node]bool{}
		ast.Inspect(file, func(node ast.Node) bool {
			if sum, ok := node.(*ast.BinaryExpr); ok && sum.Op == token.ADD {
				glued[sum.X], glued[sum.Y] = true, true
			}
			literal, ok := node.(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			query, _ := strconv.Unquote(literal.Value)
			if !startsSQL.MatchString(query) {
				return true
			}
			if glued[node] || strings.Contains(query, "%s") || strings.Count(query, "(") != strings.Count(query, ")") || strings.HasSuffix(query, " ") {
				partial++
				return true
			}
			count++
			statement, err := litesql.Translate(query)
			if err == nil {
				_, err = engine.Exec("EXPLAIN "+statement.SQL, make([]any, len(statement.Args)))
			}
			if err != nil {
				t.Errorf("%s: %v\n    %s", files.Position(literal.Pos()), err, query)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count < 400 {
		t.Errorf("found only %d queries", count)
	}
	t.Logf("%d complete queries checked, %d built in pieces left to the repository sweep", count, partial)
	_ = db
}
