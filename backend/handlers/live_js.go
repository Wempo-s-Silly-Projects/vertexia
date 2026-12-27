//go:build js && wasm

package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"sync"
	"syscall/js"
	"time"

	"github.com/gofiber/fiber/v3"
	"vertexia-frontend/backend/jsbridge"
	"vertexia-frontend/backend/service"
)

const messageSocketsPerUser = 12

// The Worker holds the live connections (worker/live.js), so this program can
// sleep while members stay connected. Here we only say who may connect; the
// Worker sees the answer and opens the connection.
func FeedSocket(c fiber.Ctx) error {
	username, _ := c.Locals("username").(string)
	userID, _ := c.Locals("user_id").(int)
	if username == "" || !service.AccountAccessAllowed(userID) {
		return fiber.ErrForbidden
	}
	if len(liveSockets("feed")) >= feedWSMaxTotal || len(liveSockets(liveTag("feed", userID))) >= feedWSMaxPerUser {
		return fiber.ErrTooManyRequests
	}
	return c.JSON(fiber.Map{"userID": userID, "username": username})
}

func MessageSocket(c fiber.Ctx) error {
	user, _ := c.Locals("messageUser").(int)
	if len(liveSockets(liveTag("messages", user))) >= messageSocketsPerUser {
		return fiber.ErrTooManyRequests
	}
	return c.JSON(fiber.Map{"userID": user})
}

func liveTag(kind string, user int) string {
	return kind + ":" + strconv.Itoa(user)
}

func liveSockets(tag string) []js.Value {
	found := js.Global().Get("vertexiaLive").Call("list", tag)
	sockets := make([]js.Value, found.Length())
	for i := range sockets {
		sockets[i] = found.Index(i)
	}
	return sockets
}

type workerConn struct{ js.Value }

func (workerConn) SetWriteDeadline(time.Time) error { return nil }

func (c workerConn) Close() error {
	c.Call("close")
	return nil
}

func (c workerConn) WriteMessage(_ int, data []byte) error {
	if !c.Call("send", string(data)).Bool() {
		return errors.New("the member is gone")
	}
	return nil
}

// getFeedClientsSnapshot also hangs up on members who were banned or closed
// their account since they connected.
func getFeedClientsSnapshot() []clientInfo {
	allowed := make(map[int]bool)
	var clients []clientInfo
	for _, socket := range liveSockets("feed") {
		user := socket.Get("userID").Int()
		if _, known := allowed[user]; !known {
			allowed[user] = service.AccountAccessAllowed(user)
		}
		if !allowed[user] {
			socket.Call("close")
			continue
		}
		clients = append(clients, clientInfo{client: &WSClient{conn: workerConn{socket}}, username: socket.Get("username").String()})
	}
	return clients
}

func closeFeedClients(username string) {
	for _, socket := range liveSockets("feed") {
		if socket.Get("username").String() == username {
			socket.Call("close")
		}
	}
}

func messageUserOnline(user int) bool { return len(liveSockets(liveTag("messages", user))) > 0 }

func onlineMessageUsers() []int {
	seen := make(map[int]bool)
	var users []int
	for _, socket := range liveSockets("messages") {
		if user := socket.Get("userID").Int(); !seen[user] {
			seen[user] = true
			users = append(users, user)
		}
	}
	return users
}

func sendMessageUpdate(user int) { sendToMessageUser(user, "update") }

func sendMessageNotification(user int, event liveNotification) {
	if data, err := json.Marshal(event); err == nil {
		sendToMessageUser(user, string(data))
	}
}

func sendToMessageUser(user int, text string) {
	sockets := liveSockets(liveTag("messages", user))
	if len(sockets) == 0 {
		return
	}
	allowed := service.AccountAccessAllowed(user)
	for _, socket := range sockets {
		if allowed {
			socket.Call("send", text)
		} else {
			socket.Call("close")
		}
	}
}

// feedLimits is per member here, not per connection.
var feedLimits = struct {
	sync.Mutex
	users map[int]*feedLimit
}{users: make(map[int]*feedLimit)}

func feedLimitFor(user int) *feedLimit {
	feedLimits.Lock()
	defer feedLimits.Unlock()
	for id, limit := range feedLimits.users {
		if id != user && time.Since(limit.since) > time.Minute {
			delete(feedLimits.users, id)
		}
	}
	if feedLimits.users[user] == nil {
		feedLimits.users[user] = &feedLimit{}
	}
	return feedLimits.users[user]
}

// The Worker calls these two:
//
//	vertexiaMessage(socket, text) -> Promise, for a message on a feed connection
//	vertexiaErase() -> Promise, on its hourly alarm
func init() {
	var oneAtATime sync.Mutex
	js.Global().Set("vertexiaMessage", js.FuncOf(func(_ js.Value, args []js.Value) any {
		socket, text := args[0], args[1].String()
		return jsbridge.Promise(func() (any, error) {
			oneAtATime.Lock()
			defer oneAtATime.Unlock()
			user := socket.Get("userID").Int()
			client := &WSClient{conn: workerConn{socket}}
			if len(text) > feedWSMaxMessageBytes || !service.AccountAccessAllowed(user) ||
				!handleFeedMessage(client, socket.Get("username").String(), feedLimitFor(user), []byte(text)) {
				_ = client.conn.Close()
			}
			return nil, nil
		})
	}))
	js.Global().Set("vertexiaErase", js.FuncOf(func(js.Value, []js.Value) any {
		return jsbridge.Promise(func() (any, error) {
			return nil, eraseClosedAccounts(context.Background(), time.Now())
		})
	}))
}
