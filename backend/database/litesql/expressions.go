package litesql

import (
	"errors"
	"fmt"
	"strings"
)

// rewriteExpressions replaces MySQL functions and operators, innermost first.
func rewriteExpressions(tokens []token) ([]token, error) {
	var out []token
	for i := 0; i < len(tokens); i++ {
		t := tokens[i]
		open := next(tokens, i)
		switch {
		case t.is("INTERVAL") && at(tokens, open).kind != symbol:
			amount, unit, end, err := readInterval(tokens, i)
			if err != nil {
				return nil, err
			}
			if out, err = shiftPrevious(out, amount, unit); err != nil {
				return nil, err
			}
			i = end
		case t.is("BINARY"):
			i = open - 1
		case t.is("<") && at(tokens, i+1).is("=") && at(tokens, i+2).is(">"):
			out = append(out, raw("IS"))
			i += 2
		case t.is("DIV"):
			out = append(out, raw("/"))
		case t.is("CURRENT_TIMESTAMP") && !at(tokens, open).is("("):
			out = append(out, raw(nowSeconds))
		case t.is("AS") && at(tokens, open).is("SIGNED"):
			out = append(out, raw("AS INTEGER"))
			i = open
		case t.is("AS") && at(tokens, open).is("CHAR"):
			out = append(out, raw("AS TEXT"))
			i = open
		case t.is("information_schema"):
			out = append(out, raw("(SELECT name AS table_name, 'main' AS table_schema FROM sqlite_master WHERE type = 'table')"))
			i += 2
		case t.is("("):
			end, err := closing(tokens, i)
			if err != nil {
				return nil, err
			}
			inner, err := rewriteExpressions(tokens[i+1 : end])
			if err != nil {
				return nil, err
			}
			out = append(out, group(inner))
			i = end
		case t.kind == word && at(tokens, open).is("(") && functions[strings.ToUpper(t.value)] != nil && !at(out, len(out)-1).is("."):
			end, err := closing(tokens, open)
			if err != nil {
				return nil, err
			}
			call, err := rewriteCall(strings.ToUpper(t.value), tokens[open+1:end])
			if err != nil {
				return nil, err
			}
			out = append(out, call)
			i = end
		default:
			out = append(out, t)
		}
	}
	return flatten(out), nil
}

const grouped kind = 100

// groups keeps bracketed runs as one token while a level is being rewritten, so
// that INTERVAL can take the whole operand before it.
type groupStore struct{ tokens []token }

func (t token) children() []token { return t.group.tokens }

func group(inner []token) token {
	return token{kind: grouped, group: &groupStore{join([]token{raw("(")}, inner, []token{raw(")")})}}
}

func callToken(tokens []token) token {
	return token{kind: grouped, group: &groupStore{tokens}}
}

func flatten(tokens []token) []token {
	var out []token
	for _, t := range tokens {
		if t.kind == grouped {
			out = append(out, flatten(t.children())...)
			continue
		}
		out = append(out, t)
	}
	return out
}

func readInterval(tokens []token, i int) (amount []token, unit string, end int, err error) {
	value := next(tokens, i)
	end = next(tokens, value)
	if k := at(tokens, value).kind; k != number && k != param {
		return nil, "", 0, errors.New("INTERVAL needs a number")
	}
	return []token{tokens[value]}, strings.ToUpper(at(tokens, end).value), end, nil
}

// shiftPrevious applies "+ INTERVAL n UNIT" to the operand already written.
func shiftPrevious(out []token, amount []token, unit string) ([]token, error) {
	out = trim(out)
	sign := at(out, len(out)-1).value
	if sign != "+" && sign != "-" {
		return nil, errors.New("INTERVAL without + or -")
	}
	out = trim(out[:len(out)-1])
	if len(out) == 0 || out[len(out)-1].kind != grouped && out[len(out)-1].value != nowSeconds {
		return nil, errors.New("INTERVAL needs a function call before it")
	}
	operand := out[len(out)-1]
	shifted, err := shift([]token{operand}, amount, unit, sign)
	if err != nil {
		return nil, err
	}
	return append(out[:len(out)-1:len(out)-1], callToken(shifted)), nil
}

func shift(value, amount []token, unit, sign string) ([]token, error) {
	factor, name := "1", ""
	switch unit {
	case "SECOND", "MINUTE", "HOUR", "DAY":
		name = strings.ToLower(unit) + "s"
	case "MICROSECOND":
		factor, name = "0.000001", "seconds"
	default:
		return nil, fmt.Errorf("unsupported interval unit %q", unit)
	}
	if sign == "-" {
		factor = "-" + factor
	}
	return join([]token{raw("strftime(" + stampForm + ", ")}, value,
		[]token{raw(", (")}, amount, []token{raw(" * " + factor + ") || ' " + name + "')")}), nil
}

type rewriter func(args [][]token) ([]token, error)

var functions map[string]rewriter

func init() {
	functions = map[string]rewriter{
		"NOW":               clock,
		"UTC_TIMESTAMP":     clock,
		"CURRENT_TIMESTAMP": clock,
		"UTC_DATE":          fixed("date('now')"),
		"CURDATE":           fixed("date('now')"),
		"DATABASE":          fixed("'main'"),
		"GREATEST":          rename("max"),
		"LEAST":             rename("min"),
		"IF":                rename("iif"),
		"CONCAT":            concat,
		"LEFT":              left,
		"SUBSTRING_INDEX":   substringIndex,
		"UNIX_TIMESTAMP":    unixTimestamp,
		"TIMESTAMPADD":      timestampAdd,
		"TIMESTAMPDIFF":     timestampDiff,
		"DATE_ADD":          dateAdd,
		"DATE_FORMAT":       dateFormat,
	}
}

func rewriteCall(name string, inner []token) (token, error) {
	var args [][]token
	if len(trim(inner)) > 0 {
		args = split(inner, ",")
	}
	if name != "DATE_ADD" {
		for i := range args {
			rewritten, err := rewriteExpressions(args[i])
			if err != nil {
				return token{}, err
			}
			args[i] = rewritten
		}
	}
	tokens, err := functions[name](args)
	if err != nil {
		return token{}, fmt.Errorf("%s: %w", name, err)
	}
	return callToken(tokens), nil
}

func arity(args [][]token, n int) error {
	if len(args) != n {
		return fmt.Errorf("got %d arguments, want %d", len(args), n)
	}
	return nil
}

func plain(tokens []token) string {
	return strings.TrimSpace(render(tokens).SQL)
}

func clock(args [][]token) ([]token, error) {
	if len(args) == 0 {
		return []token{raw(nowSeconds)}, nil
	}
	return []token{raw(nowMicros)}, nil
}

func fixed(sql string) rewriter {
	return func(args [][]token) ([]token, error) {
		return []token{raw(sql)}, arity(args, 0)
	}
}

func commaJoin(args [][]token, separator string) []token {
	var out []token
	for i, arg := range args {
		if i > 0 {
			out = append(out, raw(separator))
		}
		out = append(out, arg...)
	}
	return out
}

func rename(name string) rewriter {
	return func(args [][]token) ([]token, error) {
		return join([]token{raw(name + "(")}, commaJoin(args, ", "), []token{raw(")")}), nil
	}
}

// concat keeps MySQL's rule that one NULL makes the whole result NULL.
func concat(args [][]token) ([]token, error) {
	return join([]token{raw("(")}, commaJoin(args, " || "), []token{raw(")")}), nil
}

func left(args [][]token) ([]token, error) {
	if err := arity(args, 2); err != nil {
		return nil, err
	}
	return join([]token{raw("substr(")}, args[0], []token{raw(", 1, ")}, args[1], []token{raw(")")}), nil
}

func substringIndex(args [][]token) ([]token, error) {
	if err := arity(args, 3); err != nil {
		return nil, err
	}
	value, separator := plain(args[0]), plain(args[1])
	if plain(args[2]) != "1" || strings.Contains(value, "?") {
		return nil, errors.New("only a column and count 1 are supported")
	}
	return []token{raw(fmt.Sprintf("substr(%s, 1, instr(%s || %s, %s) - 1)", value, value, separator, separator))}, nil
}

func unixTimestamp(args [][]token) ([]token, error) {
	if len(args) == 0 {
		return []token{raw("unixepoch()")}, nil
	}
	return rename("unixepoch")(args)
}

func timestampAdd(args [][]token) ([]token, error) {
	if err := arity(args, 3); err != nil {
		return nil, err
	}
	return shift(args[2], args[1], strings.ToUpper(plain(args[0])), "+")
}

func timestampDiff(args [][]token) ([]token, error) {
	if err := arity(args, 3); err != nil {
		return nil, err
	}
	value := plain(args[2])
	if plain(args[1]) != "'1970-01-01'" || strings.Contains(value, "?") {
		return nil, errors.New("only the time since 1970-01-01 of a column is supported")
	}
	switch unit := strings.ToUpper(plain(args[0])); unit {
	case "SECOND":
		return []token{raw("unixepoch(" + value + ")")}, nil
	case "MICROSECOND":
		return []token{raw(fmt.Sprintf("(unixepoch(%s) * 1000000 + CAST(substr(%s, 21, 6) AS INTEGER))", value, value))}, nil
	default:
		return nil, fmt.Errorf("unsupported unit %q", unit)
	}
}

func dateAdd(args [][]token) ([]token, error) {
	if err := arity(args, 2); err != nil {
		return nil, err
	}
	if !at(args[1], 0).is("INTERVAL") {
		return nil, errors.New("wants an INTERVAL")
	}
	amount, unit, _, err := readInterval(args[1], 0)
	if err != nil {
		return nil, err
	}
	value, err := rewriteExpressions(args[0])
	if err != nil {
		return nil, err
	}
	return shift(value, amount, unit, "+")
}

func dateFormat(args [][]token) ([]token, error) {
	if err := arity(args, 2); err != nil {
		return nil, err
	}
	value := plain(args[0])
	switch format := plain(args[1]); format {
	case "'%Y-%m-%dT%H:%i:%s.%fZ'":
		return []token{raw("(replace(" + value + ", ' ', 'T') || 'Z')")}, nil
	case "'%Y-%m-%dT%H:%i:%sZ'":
		return []token{raw("strftime('%Y-%m-%dT%H:%M:%SZ', " + value + ")")}, nil
	case "'%b %e, %Y %H:%i'":
		return []token{raw(fmt.Sprintf("(substr('JanFebMarAprMayJunJulAugSepOctNovDec', 3 * CAST(strftime('%%m', %s) AS INTEGER) - 2, 3) || ' ' || CAST(strftime('%%d', %s) AS INTEGER) || strftime(', %%Y %%H:%%M', %s))", value, value, value))}, nil
	default:
		return nil, fmt.Errorf("unsupported format %s", format)
	}
}
