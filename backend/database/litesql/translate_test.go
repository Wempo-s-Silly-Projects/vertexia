package litesql

import (
	"reflect"
	"testing"
)

func TestTranslate(t *testing.T) {
	for _, tt := range []struct {
		name, in, want string
		args           []int
	}{
		{"row locks go", "SELECT bucks FROM users WHERE id = ? FOR UPDATE", "SELECT bucks FROM users WHERE id = ?", []int{0}},
		{"upsert", "INSERT INTO p (a, b) VALUES (?, ?) ON DUPLICATE KEY UPDATE b = VALUES(b)",
			"INSERT INTO p (a, b) VALUES (?, ?) ON CONFLICT DO UPDATE SET b = excluded.b", []int{0, 1}},
		{"upsert returning the id", "INSERT INTO p (a) VALUES (?) ON DUPLICATE KEY UPDATE id = LAST_INSERT_ID(id)",
			"INSERT INTO p (a) VALUES (?) ON CONFLICT DO UPDATE SET id = id RETURNING id", []int{0}},
		{"insert ignore", "INSERT IGNORE INTO p (a) VALUES (?)", "INSERT OR IGNORE INTO p (a) VALUES (?)", []int{0}},
		{"joined delete", "DELETE r FROM a r JOIN b ON b.id = r.b WHERE b.c = ?",
			"DELETE FROM a WHERE rowid IN (SELECT r.rowid FROM a r JOIN b ON b.id = r.b WHERE b.c = ?)", []int{0}},
		{"joined update keeps each argument with its column", "UPDATE a x JOIN b y ON y.a = x.id AND y.id = ? SET x.v = ? WHERE x.w = ?",
			"UPDATE a AS x SET v = ? WHERE x.rowid IN (SELECT x.rowid FROM a x JOIN b y ON y.a = x.id AND y.id = ? WHERE x.w = ?)", []int{1, 0, 2}},
		{"limited update", "UPDATE a SET v = ? WHERE w IS NULL LIMIT 5",
			"UPDATE a SET v = ? WHERE a.rowid IN (SELECT a.rowid FROM a WHERE w IS NULL LIMIT 5)", []int{0}},
		{"having without groups", "SELECT v * 2 AS b FROM a WHERE x = 1 OR y = 1 HAVING b > 0 ORDER BY b",
			"SELECT v * 2 AS b FROM a WHERE (x = 1 OR y = 1) AND b > 0 ORDER BY b", []int{}},
		{"null-safe equality", "SELECT a <=> b FROM c", "SELECT a IS b FROM c", []int{}},
		{"concat keeps null", "SELECT CONCAT(a, '-', b) FROM c", "SELECT (a || '-' || b) FROM c", []int{}},
		{"question mark in text is not an argument", "SELECT SUBSTRING_INDEX(icon, '?', 1) FROM c WHERE id = ?",
			"SELECT substr(icon, 1, instr(icon || '?', '?') - 1) FROM c WHERE id = ?", []int{0}},
		{"date text is padded", "UPDATE a SET t = '1970-01-01 00:00:00'", "UPDATE a SET t = '1970-01-01 00:00:00.000000'", []int{}},
		{"columns named like functions", "SELECT t.left, `date` FROM t", `SELECT t.left, "date" FROM t`, []int{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Translate(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if got.SQL != tt.want || !reflect.DeepEqual(got.Args, tt.args) {
				t.Errorf("got  %s %v\nwant %s %v", got.SQL, got.Args, tt.want, tt.args)
			}
		})
	}
}

func TestTranslateRefusesWhatItCannotKeep(t *testing.T) {
	for _, query := range []string{
		"UPDATE a x JOIN b y ON y.a = x.id SET y.v = 1",
		"DELETE b FROM a JOIN b ON b.a = a.id",
		"SELECT DATE_FORMAT(t, '%W') FROM a",
		"SELECT NOW() - INTERVAL 1 MONTH",
		"SELECT 'it\\'s'",
		"SELECT 'open",
	} {
		if got, err := Translate(query); err == nil {
			t.Errorf("%s became %s, want an error", query, got.SQL)
		}
	}
}
