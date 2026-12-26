package litesql

import (
	"errors"
	"fmt"
)

func raw(s string) token { return token{kind: symbol, value: s} }

func join(parts ...[]token) []token {
	var out []token
	for _, part := range parts {
		out = append(out, part...)
	}
	return out
}

func trim(tokens []token) []token {
	for len(tokens) > 0 && tokens[0].kind == space {
		tokens = tokens[1:]
	}
	for len(tokens) > 0 && tokens[len(tokens)-1].kind == space {
		tokens = tokens[:len(tokens)-1]
	}
	return tokens
}

// next returns the index of the first token after i that is not a space.
func next(tokens []token, i int) int {
	for i++; i < len(tokens) && tokens[i].kind == space; i++ {
	}
	return i
}

func at(tokens []token, i int) token {
	if i < 0 || i >= len(tokens) {
		return token{}
	}
	return tokens[i]
}

// closing returns the index of the bracket that closes the one at open.
func closing(tokens []token, open int) (int, error) {
	depth := 0
	for i := open; i < len(tokens); i++ {
		if tokens[i].is("(") {
			depth++
		} else if tokens[i].is(")") {
			if depth--; depth == 0 {
				return i, nil
			}
		}
	}
	return 0, errors.New("unbalanced brackets")
}

// find returns the index of the first top-level run of the given words, or -1.
func find(tokens []token, from int, words ...string) int {
	depth := 0
	for i := from; i < len(tokens); i++ {
		if tokens[i].is("(") {
			depth++
		} else if tokens[i].is(")") {
			depth--
		}
		if depth == 0 && matches(tokens, i, words) {
			return i
		}
	}
	return -1
}

func matches(tokens []token, i int, words []string) bool {
	for _, w := range words {
		if !at(tokens, i).is(w) {
			return false
		}
		i = next(tokens, i)
	}
	return true
}

// after returns the index just past a run of n words that starts at i.
func after(tokens []token, i, n int) int {
	for ; n > 1; n-- {
		i = next(tokens, i)
	}
	return i + 1
}

func split(tokens []token, separator string) [][]token {
	var parts [][]token
	start := 0
	for {
		i := find(tokens, start, separator)
		if i < 0 {
			return append(parts, trim(tokens[start:]))
		}
		parts = append(parts, trim(tokens[start:i]))
		start = i + 1
	}
}

func rewriteStatement(tokens []token) ([]token, error) {
	tokens = trim(tokens)
	tokens = dropLocks(tokens)
	var err error
	switch first := at(tokens, 0); {
	case first.is("SELECT"):
		tokens = rewriteHaving(tokens)
	case first.is("UPDATE"):
		tokens, err = rewriteUpdateJoin(tokens)
	case first.is("DELETE"):
		tokens, err = rewriteDelete(tokens)
	case first.is("INSERT"):
		tokens, err = rewriteInsert(tokens)
	}
	if err != nil {
		return nil, err
	}
	return rewriteExpressions(tokens)
}

// dropLocks removes FOR UPDATE: one transaction runs at a time here.
func dropLocks(tokens []token) []token {
	out := make([]token, 0, len(tokens))
	for i := 0; i < len(tokens); i++ {
		if matches(tokens, i, []string{"FOR", "UPDATE"}) {
			i = after(tokens, i, 2) - 1
			continue
		}
		out = append(out, tokens[i])
	}
	return trim(out)
}

// rewriteUpdateJoin turns UPDATE a JOIN b ... SET ... WHERE ... into an UPDATE of
// a alone, picking its rows with a subquery.
func rewriteUpdateJoin(tokens []token) ([]token, error) {
	set := find(tokens, 0, "SET")
	if set < 0 {
		return nil, errors.New("UPDATE without SET")
	}
	source := trim(tokens[1:set])
	joined := find(source, 0, "JOIN") >= 0
	where := find(tokens, set, "WHERE")
	if where < 0 {
		where = len(tokens)
	}
	alias, table, err := tableAlias(source)
	if err != nil {
		return nil, err
	}
	assignments, err := unqualify(tokens[set+1:where], alias.value)
	if err != nil {
		return nil, err
	}
	target := []token{raw("UPDATE "), table}
	if alias != table {
		target = append(target, raw(" AS "), alias)
	}
	target = append(target, raw(" SET "))
	if !joined && find(tokens, set, "LIMIT") < 0 {
		return join(target, assignments, []token{raw(" ")}, tokens[where:]), nil
	}
	return join(target, assignments, []token{raw(" WHERE "), alias, raw(".rowid IN (SELECT "), alias, raw(".rowid FROM ")},
		source, []token{raw(" ")}, tokens[where:], []token{raw(")")}), nil
}

// rewriteHaving moves a HAVING that filters plain rows into WHERE, where SQLite
// also accepts column aliases.
func rewriteHaving(tokens []token) []token {
	where, having := find(tokens, 0, "WHERE"), find(tokens, 0, "HAVING")
	if where < 0 || having < 0 || find(tokens, 0, "GROUP", "BY") >= 0 {
		return tokens
	}
	return join(tokens[:where+1], []token{raw(" (")}, trim(tokens[where+1:having]), []token{raw(") AND")}, tokens[having+1:])
}

func tableAlias(source []token) (alias, table token, err error) {
	table = at(source, 0)
	if table.kind != word {
		return token{}, token{}, errors.New("statement without a table")
	}
	alias = at(source, next(source, 0))
	if alias.is("AS") {
		alias = at(source, next(source, next(source, 0)))
	}
	for _, keyword := range []string{"JOIN", "LEFT", "INNER", "WHERE", "ORDER"} {
		if alias.is(keyword) {
			return table, table, nil
		}
	}
	if alias.kind != word {
		return table, table, nil
	}
	return alias, table, nil
}

// unqualify strips the table alias from assigned columns, which SQLite rejects.
func unqualify(tokens []token, alias string) ([]token, error) {
	var out []token
	for i, assignment := range split(tokens, ",") {
		if i > 0 {
			out = append(out, raw(", "))
		}
		if at(assignment, 1).is(".") {
			if !assignment[0].is(alias) {
				return nil, fmt.Errorf("UPDATE sets a column of joined table %s", assignment[0].value)
			}
			assignment = assignment[2:]
		}
		out = append(out, assignment...)
	}
	return out, nil
}

func rewriteDelete(tokens []token) ([]token, error) {
	from := find(tokens, 0, "FROM")
	if from < 0 {
		return nil, errors.New("DELETE without FROM")
	}
	source := trim(tokens[from+1:])
	alias, table, err := tableAlias(source)
	if err != nil {
		return nil, err
	}
	named := trim(tokens[1:from])
	if len(named) == 0 && find(source, 0, "LIMIT") < 0 {
		return tokens, nil
	}
	if len(named) > 0 && (len(named) != 1 || !named[0].is(alias.value)) {
		return nil, errors.New("DELETE names a table other than the first one")
	}
	return join([]token{raw("DELETE FROM "), table, raw(" WHERE rowid IN (SELECT "), alias, raw(".rowid FROM ")},
		source, []token{raw(")")}), nil
}

func rewriteInsert(tokens []token) ([]token, error) {
	if matches(tokens, 0, []string{"INSERT", "IGNORE"}) {
		return join([]token{raw("INSERT OR IGNORE")}, tokens[after(tokens, 0, 2):]), nil
	}
	i := find(tokens, 0, "ON", "DUPLICATE", "KEY", "UPDATE")
	if i < 0 {
		return tokens, nil
	}
	updates := trim(tokens[after(tokens, i, 4):])
	returning := []token(nil)
	out := join(tokens[:i], []token{raw("ON CONFLICT DO UPDATE SET ")})
	for j := 0; j < len(updates); j++ {
		call := updates[j].is("VALUES") || updates[j].is("LAST_INSERT_ID")
		open := next(updates, j)
		if !call || !at(updates, open).is("(") {
			out = append(out, updates[j])
			continue
		}
		end, err := closing(updates, open)
		if err != nil {
			return nil, err
		}
		column := trim(updates[open+1 : end])
		if updates[j].is("VALUES") {
			out = append(out, raw("excluded."))
		} else {
			returning = join([]token{raw(" RETURNING ")}, column)
		}
		out = append(out, column...)
		j = end
	}
	return append(out, returning...), nil
}
