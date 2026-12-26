package repository

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"vertexia-frontend/backend/database/litesql/litetest"
	"vertexia-frontend/backend/models"
)

func seeded(t *testing.T) *sql.DB {
	t.Helper()
	db, _ := litetest.Open(t)
	seedSweep(t, db)
	return db
}

func number(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

func TestErasingAnAccountLeavesNothingBehind(t *testing.T) {
	db := seeded(t)
	ctx, accounts := context.Background(), NewAccountRepository(db)
	closed := time.Now().Add(-48 * time.Hour)
	if err := accounts.CloseAccount(ctx, 2, "x", closed); err != nil {
		t.Fatal(err)
	}
	if due, err := accounts.DueAccounts(ctx, time.Now().Add(-24*time.Hour)); err != nil || len(due) != 1 || due[0] != 2 {
		t.Fatalf("due accounts %v, %v", due, err)
	}
	var files AccountFiles
	keep := func(f AccountFiles) error { files = f; return nil }
	if err := accounts.PurgeAccount(ctx, 2, time.Now().Add(-72*time.Hour), keep); err != nil {
		t.Fatal(err)
	}
	if number(t, db, "SELECT COUNT(*) FROM users WHERE id = 2") != 1 {
		t.Fatal("erased before it was due")
	}
	if err := accounts.PurgeAccount(ctx, 2, time.Now(), keep); err != nil {
		t.Fatal(err)
	}
	if files.UserID != 2 || len(files.Entries) == 0 {
		t.Errorf("files to remove: %+v", files)
	}
	// Every column that points at a member, straight from the layout.
	rows, err := db.Query(`SELECT m.name, f."from" FROM sqlite_master m JOIN pragma_foreign_key_list(m.name) f
		WHERE m.type = 'table' AND f."table" = 'users'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	checked := 0
	for rows.Next() {
		var table, column string
		if err := rows.Scan(&table, &column); err != nil {
			t.Fatal(err)
		}
		checked++
		if n := number(t, db, "SELECT COUNT(*) FROM "+table+" WHERE "+column+" = 2"); n != 0 {
			t.Errorf("%s.%s still has %d rows", table, column, n)
		}
	}
	if checked < 40 {
		t.Errorf("checked only %d columns", checked)
	}
	if number(t, db, "SELECT COUNT(*) FROM users") != 2 {
		t.Error("other members were touched")
	}
}

func TestBuyingASpecialMovesTheMoneyOnce(t *testing.T) {
	db := seeded(t)
	shop := NewShopRepository(db)
	if _, err := db.Exec("UPDATE shopitem SET stock = 0 WHERE id = 2"); err != nil {
		t.Fatal(err)
	}
	before := number(t, db, "SELECT SUM(bucks) FROM users")
	if _, err := shop.BuySpecialListing(1, 2, 1, 0); err != nil {
		t.Fatal(err)
	}
	if owner := number(t, db, "SELECT uid FROM crate WHERE id = 2"); owner != 1 {
		t.Errorf("owner is %d", owner)
	}
	if got := number(t, db, "SELECT bucks FROM users WHERE id = 1"); got != 4995 {
		t.Errorf("buyer has %d", got)
	}
	if after := number(t, db, "SELECT SUM(bucks) FROM users"); after > before {
		t.Errorf("vertices appeared from nowhere: %d then %d", before, after)
	}
	if _, err := shop.BuySpecialListing(3, 2, 1, 0); err == nil {
		t.Error("a sold listing was sold again")
	}
}

func TestTradeSwapsItems(t *testing.T) {
	db := seeded(t)
	if _, err := db.Exec("UPDATE shop_special_copies SET listing_price = 0"); err != nil {
		t.Fatal(err)
	}
	ctx, trades := context.Background(), NewTradeRepository(NewShopRepository(db))
	terms := models.TradeTerms{Give: []int{1}, Receive: []int{2}}
	id, created, err := trades.Create(ctx, 1, 2, terms, 0, strings.Repeat("ab", 16))
	if err != nil || !created {
		t.Fatalf("create: %v %v", created, err)
	}
	if again, created, err := trades.Create(ctx, 1, 2, terms, 0, strings.Repeat("ab", 16)); err != nil || created || again != id {
		t.Errorf("sending the same offer twice: %d %v %v", again, created, err)
	}
	if n, err := trades.InboundCount(ctx, 2); err != nil || n < 1 {
		t.Errorf("inbound %d, %v", n, err)
	}
	if _, err := trades.Respond(ctx, id, 2, "accept"); err != nil {
		t.Fatal(err)
	}
	if a, b := number(t, db, "SELECT uid FROM crate WHERE id = 1"), number(t, db, "SELECT uid FROM crate WHERE id = 2"); a != 2 || b != 1 {
		t.Errorf("owners are %d and %d", a, b)
	}
}

func TestBanShowsUntilItRunsOut(t *testing.T) {
	db := seeded(t)
	ctx, accounts, mods := context.Background(), NewAccountRepository(db), NewModHistoryRepository(db)
	if _, err := db.Exec("UPDATE users SET power = 0 WHERE id = 2"); err != nil {
		t.Fatal(err)
	}
	if err := mods.Ban(ctx, 1, 2, "spam", 1); err != nil {
		t.Fatal(err)
	}
	if _, ban, err := accounts.AccessStatus(2); err != nil || ban == nil || ban.Reason != "spam" || !ban.ExpiresAt.Valid {
		t.Fatalf("ban %+v, %v", ban, err)
	}
	if _, err := db.Exec("UPDATE modhist SET expires_at = NOW() - INTERVAL 1 MINUTE WHERE uid = 2"); err != nil {
		t.Fatal(err)
	}
	if _, ban, err := accounts.AccessStatus(2); err != nil || ban != nil {
		t.Errorf("ran-out ban %+v, %v", ban, err)
	}
}

func TestUsernamesIgnoreCapitals(t *testing.T) {
	db := seeded(t)
	users := NewUserRepository(db)
	if err := users.ChangeUsername(1, "user1", "USER2", 100); err == nil {
		t.Error("took a name that differs only in capitals")
	}
	if err := users.ChangeUsername(1, "user1", "fresh", 100); err != nil {
		t.Fatal(err)
	}
	if got := number(t, db, "SELECT bucks FROM users WHERE id = 1"); got != 4900 {
		t.Errorf("paid with %d left", got)
	}
}
