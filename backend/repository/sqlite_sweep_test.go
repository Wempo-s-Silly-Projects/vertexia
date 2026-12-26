package repository

import (
	"archive/zip"
	"context"
	"database/sql"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"vertexia-frontend/backend/database/litesql/litetest"
)

// argument makes a plausible value of any type a repository method takes.
func argument(t reflect.Type, seed int, text string) reflect.Value {
	switch t {
	case reflect.TypeOf((*context.Context)(nil)).Elem():
		return reflect.ValueOf(context.Background())
	case reflect.TypeOf((*zip.Writer)(nil)):
		return reflect.ValueOf(zip.NewWriter(io.Discard))
	case reflect.TypeOf(time.Time{}):
		return reflect.ValueOf(time.Now())
	}
	value := reflect.New(t).Elem()
	switch t.Kind() {
	case reflect.Int, reflect.Int64, reflect.Int32, reflect.Int16, reflect.Int8:
		value.SetInt(int64(seed))
	case reflect.Uint, reflect.Uint64, reflect.Uint32, reflect.Uint16, reflect.Uint8:
		value.SetUint(uint64(seed))
	case reflect.Bool:
		value.SetBool(seed%2 == 0)
	case reflect.String:
		value.SetString(text)
	case reflect.Pointer:
		value.Set(reflect.New(t.Elem()))
		value.Elem().Set(argument(t.Elem(), seed, text))
	case reflect.Slice:
		value.Set(reflect.MakeSlice(t, 1, 1))
		value.Index(0).Set(argument(t.Elem(), seed, text))
	case reflect.Array:
		for i := 0; i < t.Len(); i++ {
			value.Index(i).Set(argument(t.Elem(), seed, text))
		}
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			if t.Field(i).IsExported() {
				value.Field(i).Set(argument(t.Field(i).Type, seed, text))
			}
		}
	case reflect.Func:
		value.Set(reflect.MakeFunc(t, func([]reflect.Value) []reflect.Value {
			out := make([]reflect.Value, t.NumOut())
			for i := range out {
				out[i] = reflect.Zero(t.Out(i))
			}
			return out
		}))
	}
	return value
}

func seedSweep(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, statement := range []string{
		`INSERT INTO users (id, username, displayname, mail, password, bucks, bits, power, creation_date) VALUES (%d, 'user%[1]d', 'User %[1]d', 'user%[1]d@example.com', 'x', 5000, 5000, 5, '2020-01-01 00:00:00')`,
		`INSERT INTO avatar (id) VALUES (%d)`,
		`INSERT INTO forum_boards (id, name) VALUES (%d, 'Board')`,
		`INSERT INTO forum_threads (id, board_id, user_id, title, body) VALUES (%d, 1, %[1]d, 'T', 'B')`,
		`INSERT INTO forum_replies (id, thread_id, user_id, body) VALUES (%d, 1, %[1]d, 'R')`,
		`INSERT INTO community_images (id, owner_id, content_type, content) VALUES (%d, %[1]d, 'image/png', 'x')`,
		`INSERT INTO forum_images (id, thread_id, image_id) VALUES (%d, 1, %[1]d)`,
		`INSERT INTO feed (id, user_id, status) VALUES (%d, %[1]d, 'hello')`,
		`INSERT INTO ffeed (id, userid, status) VALUES (%d, %[1]d, 'hello')`,
		`INSERT INTO feed_comments (id, feed_id, user_id, feed_type, comment) VALUES (%d, 1, %[1]d, 'worldwide', 'c')`,
		`INSERT INTO feed_images (id, feed_id, feed_type, image_id) VALUES (%d, 1, 'worldwide', %[1]d)`,
		`INSERT INTO comments (id, target_type, target_id, user_id, body) VALUES (%d, 'shop', 1, %[1]d, 'c')`,
		`INSERT INTO clans (id, name, slug, owner_id) VALUES (%d, 'Clan %[1]d', 'clan-%[1]d', %[1]d)`,
		`INSERT INTO clan_roles (id, clan_id, name, is_owner, is_default) VALUES (%d, %[1]d, 'Owner', 1, 1)`,
		`INSERT INTO clan_members (id, clan_id, user_id, role_id) VALUES (%d, %[1]d, %[1]d, %[1]d)`,
		`INSERT INTO clan_wall_posts (id, clan_id, user_id, body) VALUES (%d, %[1]d, %[1]d, 'w')`,
		`INSERT INTO clan_announcements (id, clan_id, user_id, title, body) VALUES (%d, %[1]d, %[1]d, 't', 'b')`,
		`INSERT INTO clan_join_requests (id, clan_id, user_id) VALUES (%d, %[1]d, 1)`,
		`INSERT INTO games (id, name, creatorid, genre) VALUES (%d, 'Game', %[1]d, 'fun')`,
		`INSERT INTO shop (id, creator_id, name) VALUES (%d, %[1]d, 'Old')`,
		`INSERT INTO inventory (user_id, item_id) VALUES (%d, %[1]d)`,
		`INSERT INTO shopitem (id, cid, name, special, approval_state, onsale, original_stock, stock) VALUES (%d, %[1]d, 'Hat', 'true', 'approved', 'true', 5, 3)`,
		`INSERT INTO crate (id, iid, uid) VALUES (%d, %[1]d, %[1]d)`,
		`INSERT INTO shop_special_copies (crate_id, item_id, serial, listing_price) VALUES (%d, %[1]d, 1, 5)`,
		`INSERT INTO shop_gifts (id, item_id, sender_id, recipient_id) VALUES (%d, 1, 2, %[1]d)`,
		`INSERT INTO profile_banners (id, user_id) VALUES (%d, %[1]d)`,
		`INSERT INTO outfits (id, user_id, name) VALUES (%d, %[1]d, 'fit')`,
		`INSERT INTO assets (id, uid, name, type, file_path) VALUES (%d, %[1]d, 'a', 'image', 'p')`,
		`INSERT INTO modhist (id, uid, admin_id, action_type, reason) VALUES (%d, 3, 1, 'warn', 'r')`,
		`INSERT INTO reports (id, reporter_id, target_type, target_id, reason) VALUES (%d, 1, 'user', 2, 'r')`,
		`INSERT INTO message_groups (id, name, created_by, client_key) VALUES (%d, 'g', %[1]d, 'k')`,
		`INSERT INTO message_group_members (group_id, user_id) VALUES (%d, 1)`,
		`INSERT INTO group_messages (id, thread_id, sender_id, client_key, body) VALUES (%d, %[1]d, 1, 'k', 'm')`,
		`INSERT INTO economy_transactions (id, kind, actor_id, vertices) VALUES (%d, 'purchase', %[1]d, 5)`,
		`INSERT INTO promo_codes (id, code, item_id, vertices) VALUES (%d, 'CODE%[1]d', 1, 5)`,
		`INSERT INTO promo_code_redemptions (promo_code_id, user_id) VALUES (%d, 1)`,
		`INSERT INTO economy_reset_balances (user_id, vertices, tickets) VALUES (%d, 5, 5)`,
		`INSERT INTO economy_reset_vault_copies (crate_id, item_id, serial, owner_id) VALUES (%d, 1, 1, 1)`,
		`INSERT INTO economy_reset_vault_items (item_id, original_supply) VALUES (%d, 5)`,
		`INSERT INTO oldusernames (uid, ousername) VALUES (%d, 'old%[1]d')`,
	} {
		for i := 1; i <= 3; i++ {
			if _, err := db.Exec(fmt.Sprintf(statement, i)); err != nil {
				t.Fatalf("seed %s: %v", statement, err)
			}
		}
	}
	for _, statement := range []string{
		`INSERT INTO economy_reset_run (id) VALUES (1)`,
		`INSERT INTO friends (uid, fid, state) VALUES (1, 2, 'accepted'), (3, 1, 'pending'), (3, 2, 'accepted')`,
		`INSERT INTO followers (follower_id, following_id) VALUES (1, 2), (2, 1)`,
		`INSERT INTO message_threads (id, user_low, user_high) VALUES (1, 1, 2)`,
		`INSERT INTO direct_messages (id, thread_id, sender_id, client_key, body) VALUES (1, 1, 1, 'k', 'hi'), (2, 1, 2, 'j', 'yo')`,
		`INSERT INTO trade_offers (id, sender_id, receiver_id, expires_at) VALUES (1, 1, 2, NOW() + INTERVAL 7 DAY)`,
		`INSERT INTO trade_offer_items (trade_id, side, slot, crate_id, item_id, item_name, item_type) VALUES (1, 'sender', 0, 1, 1, 'Hat', 'hat')`,
		`INSERT INTO archived_message_threads (id, title) VALUES (1, 'old')`,
		`INSERT INTO archived_message_members (thread_id, user_id) VALUES (1, 1)`,
		`INSERT INTO archived_messages (id, thread_id, sender_id, body) VALUES (1, 1, 2, 'x')`,
		`INSERT INTO modhist (uid, admin_id, action_type, reason, status, expires_at) VALUES (3, 1, 'ban', 'r', 'active', NOW() + INTERVAL 1 DAY)`,
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("seed %s: %v", statement, err)
		}
	}
}

// isQueryBug separates "SQLite can't run this" from ordinary refusals such as
// a broken constraint, which made-up arguments are bound to cause.
func isQueryBug(message string) bool {
	return !strings.Contains(message, "constraint failed")
}

// TestEveryQueryRunsOnSQLite calls every repository method with made-up values
// on a small seeded database.
func TestEveryQueryRunsOnSQLite(t *testing.T) {
	constructors := []func(*sql.DB) any{
		func(db *sql.DB) any { return NewUserRepository(db) },
		func(db *sql.DB) any { return NewAccountRepository(db) },
		func(db *sql.DB) any { return NewAssetRepository(db) },
		func(db *sql.DB) any { return NewAvatarRepository(db) },
		func(db *sql.DB) any { return NewBannerRepository(db) },
		func(db *sql.DB) any { return NewClanRepository(db) },
		func(db *sql.DB) any { return NewCommentRepository(db) },
		func(db *sql.DB) any { return NewFeedRepository(db) },
		func(db *sql.DB) any { return NewForumRepository(db) },
		func(db *sql.DB) any { return NewFriendRepository(db) },
		func(db *sql.DB) any { return NewGameRepository(db) },
		func(db *sql.DB) any { return NewMessageRepository(db) },
		func(db *sql.DB) any { return NewModHistoryRepository(db) },
		func(db *sql.DB) any { return NewTradeRepository(NewShopRepository(db)) },
		func(db *sql.DB) any { return NewJevCacheRepository(db) },
		func(db *sql.DB) any { return NewSubmissionFilterRepository(db) },
		func(db *sql.DB) any { return NewReportRepository(db) },
		func(db *sql.DB) any { return NewShopRepository(db) },
	}
	texts := []string{"x", "user", "item", "game", "thread", "reply", "feed", "friends-feed", "feed-comment", "comment",
		"clan", "clan-post", "clan-announcement", "message", "group-message", "archived-message", "worldwide", "friends",
		"shop", "asset", "image", "title", "body", "files", "hat", "approved", "pending", "active", "name", "alice1", "CODE1"}
	db, engine := litetest.Open(t)
	seedSweep(t, db)
	seeded, err := engine.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	for _, construct := range constructors {
		repoType := reflect.TypeOf(construct(nil))
		for m := 0; m < repoType.NumMethod(); m++ {
			t.Run(repoType.Elem().Name()+"."+repoType.Method(m).Name, func(t *testing.T) {
				t.Parallel()
				sweepMethod(t, construct, m, texts, seeded)
			})
		}
	}
}

func sweepMethod(t *testing.T, construct func(*sql.DB) any, m int, texts []string, seeded []byte) {
	problems := map[string]bool{}
	reached := 0
	db, engine := litetest.OpenSnapshot(t, seeded)
	for i, text := range texts {
		if engine.Writes > 0 {
			db, engine = litetest.OpenSnapshot(t, seeded)
		}
		before := engine.Runs
		method := reflect.ValueOf(construct(db)).Method(m)
		args := make([]reflect.Value, method.Type().NumIn())
		for a := range args {
			args[a] = argument(method.Type().In(a), 1+(i+a)%3, text)
		}
		call(method, args, func(message string) { problems[message] = true })
		reached += engine.Runs - before
		for _, failure := range engine.Failures {
			if isQueryBug(failure) {
				problems[failure] = true
			}
		}
	}
	if reached == 0 {
		t.Log("reached no query")
	}
	for p := range problems {
		t.Error(p)
	}
}

func call(method reflect.Value, args []reflect.Value, report func(string)) {
	defer func() {
		if r := recover(); r != nil {
			report(fmt.Sprintf("panic: %v", r))
		}
	}()
	var results []reflect.Value
	if method.Type().IsVariadic() {
		results = method.CallSlice(args)
	} else {
		results = method.Call(args)
	}
	for _, result := range results {
		err, ok := result.Interface().(error)
		if !ok || err == nil {
			continue
		}
		if m := err.Error(); strings.Contains(m, "Scan error") || strings.Contains(m, "translate") || strings.Contains(m, "litesql") {
			report(m)
		}
	}
}
