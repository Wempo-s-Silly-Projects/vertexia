// Package litesql lets the Vertexia backend, which is written for MySQL, run on
// SQLite. It provides a database/sql driver that rewrites each MySQL statement
// and hands it to an Engine (Cloudflare Durable Object storage when deployed).
//
// Part of Wempo's port of the VERTEXIA website, AGPL-3.0-or-later.
package litesql

import (
	"fmt"
	"strings"
	"sync"
)

const (
	nowSeconds = "strftime('%Y-%m-%d %H:%M:%S.000000','now')"
	nowMicros  = "strftime('%Y-%m-%d %H:%M:%f000','now')"
	stampForm  = "'%Y-%m-%d %H:%M:%f000'"
)

// Statement is a translated query. Args[i] is the index of the original
// argument that belongs to the i-th placeholder.
type Statement struct {
	SQL  string
	Args []int
}

type kind int

const (
	space kind = iota
	word
	number
	text
	param
	symbol
)

type token struct {
	kind  kind
	value string
	arg   int
	group *groupStore
}

func (t token) is(value string) bool {
	return (t.kind == word || t.kind == symbol) && strings.EqualFold(t.value, value)
}

var translated sync.Map

// Translate rewrites one MySQL statement as SQLite.
func Translate(query string) (Statement, error) {
	if cached, ok := translated.Load(query); ok {
		return cached.(Statement), nil
	}
	tokens, err := tokenize(query)
	if err != nil {
		return Statement{}, err
	}
	tokens, err = rewriteStatement(tokens)
	if err != nil {
		return Statement{}, fmt.Errorf("translate %q: %w", query, err)
	}
	result := render(tokens)
	translated.Store(query, result)
	return result, nil
}

func render(tokens []token) Statement {
	var sql strings.Builder
	args := []int{}
	for _, t := range tokens {
		sql.WriteString(t.value)
		if t.kind == param {
			args = append(args, t.arg)
		}
	}
	return Statement{SQL: strings.TrimSpace(sql.String()), Args: args}
}

func isWordByte(c byte) bool {
	return c == '_' || c == '$' || c >= 0x80 || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func tokenize(query string) ([]token, error) {
	var tokens []token
	params := 0
	for i := 0; i < len(query); {
		start, c := i, query[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			for i < len(query) && strings.IndexByte(" \t\n\r", query[i]) >= 0 {
				i++
			}
			tokens = append(tokens, token{kind: space, value: " "})
		case c == '\'' || c == '"' || c == '`':
			value, end, err := readQuoted(query, i)
			if err != nil {
				return nil, err
			}
			i = end
			tokens = append(tokens, token{kind: quotedKind(c), value: value})
		case c == '?':
			tokens = append(tokens, token{kind: param, value: "?", arg: params})
			params++
			i++
		case isWordByte(c):
			for i < len(query) && isWordByte(query[i]) {
				i++
			}
			t := token{kind: word, value: query[start:i]}
			if c >= '0' && c <= '9' {
				t.kind = number
			}
			tokens = append(tokens, t)
		case strings.HasPrefix(query[i:], "--") || c == '#' || strings.HasPrefix(query[i:], "/*"):
			return nil, fmt.Errorf("comment in statement %q", query)
		default:
			i++
			tokens = append(tokens, token{kind: symbol, value: string(c)})
		}
	}
	return tokens, nil
}

func quotedKind(quote byte) kind {
	if quote == '`' {
		return word
	}
	return text
}

// readQuoted returns the literal in SQLite form. MySQL backslash escapes become
// the character they stand for.
func readQuoted(query string, start int) (string, int, error) {
	quote := query[start]
	var body strings.Builder
	for i := start + 1; i < len(query); i++ {
		c := query[i]
		switch {
		case c == quote && i+1 < len(query) && query[i+1] == quote:
			body.WriteByte(c)
			i++
		case c == quote:
			if quote == '`' {
				return "\"" + strings.ReplaceAll(body.String(), "\"", "\"\"") + "\"", i + 1, nil
			}
			value := body.String()
			if isStamp(value) {
				value = canonicalStamp(value)
			}
			return "'" + strings.ReplaceAll(value, "'", "''") + "'", i + 1, nil
		case c == '\\' && quote != '`':
			return "", 0, fmt.Errorf("backslash in a literal of %q", query)
		default:
			body.WriteByte(c)
		}
	}
	return "", 0, fmt.Errorf("unterminated literal in %q", query)
}

// isStamp reports whether s is a MySQL DATETIME, with or without a fraction.
func isStamp(s string) bool {
	if len(s) != 19 && (len(s) < 21 || len(s) > 26) {
		return false
	}
	const shape = "0000-00-00 00:00:00.000000"
	for i := 0; i < len(s); i++ {
		digit := s[i] >= '0' && s[i] <= '9'
		if shape[i] == '0' && !digit || shape[i] != '0' && s[i] != shape[i] {
			return false
		}
	}
	return true
}

// canonicalStamp pads a DATETIME to microseconds, so that text order is time order.
func canonicalStamp(s string) string {
	if len(s) == 19 {
		s += "."
	}
	return s + strings.Repeat("0", 26-len(s))
}
