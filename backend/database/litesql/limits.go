package litesql

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// What a Durable Object's database takes in one query:
// https://developers.cloudflare.com/durable-objects/platform/limits/
const (
	maxValues  = 100
	maxPattern = 50
)

// fitLimits rewrites a query that is over a limit. Long searches look for the
// start of what was typed, and long lists get their whole numbers written into
// the query itself.
func fitLimits(query string, values []any) (string, []any) {
	if strings.Contains(query, "LIKE") {
		for i, value := range values {
			if text, ok := value.(string); ok && len(text) > maxPattern && strings.HasSuffix(text, "%") {
				values[i] = shortenPattern(text)
			}
		}
	}
	if len(values) <= maxValues {
		return query, values
	}
	var out strings.Builder
	var kept []any
	next, extra := 0, len(values)-maxValues
	quote := byte(0)
	for i := range len(query) {
		c := query[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"' || c == '`':
			quote = c
		case c == '?':
			number, whole := values[next].(int64)
			if extra > 0 && whole {
				out.WriteString(strconv.FormatInt(number, 10))
				extra--
			} else {
				out.WriteByte(c)
				kept = append(kept, values[next])
			}
			next++
			continue
		}
		out.WriteByte(c)
	}
	return out.String(), kept
}

func shortenPattern(text string) string {
	end := maxPattern - 1
	for !utf8.RuneStart(text[end]) {
		end--
	}
	// Never leave half of an escaped character ("!_") behind.
	return strings.TrimRight(text[:end], "!") + "%"
}
