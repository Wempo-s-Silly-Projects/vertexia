//go:build !js

package handlers

import (
	"sync"
	"time"

	"github.com/gofiber/contrib/v3/websocket"
	"vertexia-frontend/backend/service"
)

// FeedSocket and MessageSocket keep the live connections in this program.
// live_js.go does the same job when a Worker holds them.
var (
	FeedSocket    = websocket.New(FeedWS)
	MessageSocket = websocket.New(messageWS)
)

func getFeedClientsSnapshot() []clientInfo {
	feedHubMu.Lock()
	defer feedHubMu.Unlock()
	clients := make([]clientInfo, 0, len(feedClients))
	for client, uName := range feedClients {
		clients = append(clients, clientInfo{client: client, username: uName})
	}
	return clients
}

func closeFeedClients(username string) {
	feedHubMu.Lock()
	defer feedHubMu.Unlock()
	for client, name := range feedClients {
		if name == username {
			_ = client.conn.Close()
			delete(feedClients, client)
		}
	}
}

type messageSubscription struct {
	updates       chan struct{}
	notifications chan liveNotification
}

var messageSockets = struct {
	sync.Mutex
	users map[int]map[*messageSubscription]struct{}
}{users: make(map[int]map[*messageSubscription]struct{})}

func messageUserOnline(user int) bool {
	messageSockets.Lock()
	defer messageSockets.Unlock()
	return len(messageSockets.users[user]) > 0
}

func onlineMessageUsers() []int {
	messageSockets.Lock()
	defer messageSockets.Unlock()
	users := make([]int, 0, len(messageSockets.users))
	for user := range messageSockets.users {
		users = append(users, user)
	}
	return users
}

func sendMessageUpdate(user int) {
	messageSockets.Lock()
	defer messageSockets.Unlock()
	for subscriber := range messageSockets.users[user] {
		select {
		case subscriber.updates <- struct{}{}:
		default:
		}
	}
}

func sendMessageNotification(user int, event liveNotification) {
	messageSockets.Lock()
	defer messageSockets.Unlock()
	for subscriber := range messageSockets.users[user] {
		select {
		case subscriber.notifications <- event:
		default:
		}
	}
}

func messageWS(conn *websocket.Conn) {
	socket := conn.Conn
	defer socket.Close()
	user := conn.Locals("messageUser").(int)
	subscriber := &messageSubscription{
		updates:       make(chan struct{}, 1),
		notifications: make(chan liveNotification, 32),
	}
	messageSockets.Lock()
	if len(messageSockets.users[user]) >= 12 {
		messageSockets.Unlock()
		return
	}
	if messageSockets.users[user] == nil {
		messageSockets.users[user] = make(map[*messageSubscription]struct{})
	}
	messageSockets.users[user][subscriber] = struct{}{}
	messageSockets.Unlock()
	defer func() {
		messageSockets.Lock()
		delete(messageSockets.users[user], subscriber)
		if len(messageSockets.users[user]) == 0 {
			delete(messageSockets.users, user)
		}
		messageSockets.Unlock()
	}()

	const pongWait = 55 * time.Second
	socket.SetReadLimit(256)
	_ = socket.SetReadDeadline(time.Now().Add(pongWait))
	socket.SetPongHandler(func(string) error {
		return socket.SetReadDeadline(time.Now().Add(pongWait))
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _, _ = socket.ReadMessage()
	}()

	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()
	select {
	case subscriber.updates <- struct{}{}:
	default:
	}
	for {
		select {
		case <-done:
			return
		case <-ping.C:
			if !service.AccountAccessAllowed(user) ||
				socket.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second)) != nil {
				return
			}
		case <-subscriber.updates:
			_ = socket.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if socket.WriteMessage(websocket.TextMessage, []byte("update")) != nil {
				return
			}
		case event := <-subscriber.notifications:
			_ = socket.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if socket.WriteJSON(event) != nil {
				return
			}
		}
	}
}
