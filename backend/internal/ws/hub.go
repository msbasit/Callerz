package ws

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/callerz/callerz/internal/auth"
	"github.com/callerz/callerz/internal/chat"
	"github.com/callerz/callerz/internal/meetings"
	"github.com/callerz/callerz/internal/models"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool { return true }, // tighten in prod via allowed origins
}

type Client struct {
	hub         *Hub
	conn        *websocket.Conn
	send        chan []byte
	ctx         context.Context
	userID      string
	displayName string
	roomSlug    string
	roomID      string
}

type Hub struct {
	rooms    map[string]map[*Client]bool
	register chan *Client
	unregister chan *Client
	broadcast chan roomMessage
	mu       sync.RWMutex

	auth     *auth.Service
	meetings *meetings.Service
	chat     *chat.Service
}

type roomMessage struct {
	roomSlug string
	data     []byte
	sender   *Client
}

func NewHub(authSvc *auth.Service, meetingSvc *meetings.Service, chatSvc *chat.Service) *Hub {
	return &Hub{
		rooms:      make(map[string]map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan roomMessage, 256),
		auth:       authSvc,
		meetings:   meetingSvc,
		chat:       chatSvc,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if h.rooms[client.roomSlug] == nil {
				h.rooms[client.roomSlug] = make(map[*Client]bool)
			}
			h.rooms[client.roomSlug][client] = true
			h.mu.Unlock()
			h.notifyPresence(client, "online")

		case client := <-h.unregister:
			h.mu.Lock()
			if clients, ok := h.rooms[client.roomSlug]; ok {
				if _, ok := clients[client]; ok {
					delete(clients, client)
					close(client.send)
					if len(clients) == 0 {
						delete(h.rooms, client.roomSlug)
					}
				}
			}
			h.mu.Unlock()
			h.notifyPresence(client, "offline")

		case msg := <-h.broadcast:
			h.mu.RLock()
			clients := h.rooms[msg.roomSlug]
			for client := range clients {
				if msg.sender != nil && client == msg.sender {
					continue
				}
				select {
				case client.send <- msg.data:
				default:
					go func(c *Client) { h.unregister <- c }(client)
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) notifyPresence(client *Client, status string) {
	payload, _ := json.Marshal(models.WSMessage{
		Type: "presence.update",
		Payload: models.PresencePayload{
			UserID: client.userID, DisplayName: client.displayName, Status: status,
		},
	})
	h.broadcast <- roomMessage{roomSlug: client.roomSlug, data: payload}
}

func (h *Hub) HandleWS(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	roomSlug := r.URL.Query().Get("room")
	if token == "" || roomSlug == "" {
		http.Error(w, "token and room required", http.StatusBadRequest)
		return
	}

	claims, err := h.auth.ParseToken(token)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	room, err := h.meetings.GetRoomBySlug(r.Context(), roomSlug)
	if err != nil {
		http.Error(w, "room not found", http.StatusNotFound)
		return
	}
	member, _ := h.meetings.IsMember(r.Context(), room.ID, claims.UserID)
	if !member {
		http.Error(w, "not a member", http.StatusForbidden)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := &Client{
		hub: h, conn: conn, send: make(chan []byte, 64), ctx: r.Context(),
		userID: claims.UserID, displayName: claims.DisplayName,
		roomSlug: roomSlug, roomID: room.ID,
	}
	h.register <- client

	// Send chat history
	msgs, _ := h.chat.History(r.Context(), room.ID, 50, nil)
	history, _ := json.Marshal(models.WSMessage{Type: "chat.history", Payload: msgs})
	client.send <- history

	// Send current participants
	h.sendParticipants(client)

	go client.writePump()
	go client.readPump()
}

func (h *Hub) sendParticipants(client *Client) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	var participants []models.PresencePayload
	for c := range h.rooms[client.roomSlug] {
		participants = append(participants, models.PresencePayload{
			UserID: c.userID, DisplayName: c.displayName, Status: "online",
		})
	}
	payload, _ := json.Marshal(models.WSMessage{Type: "presence.list", Payload: participants})
	client.send <- payload
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		_ = c.conn.Close()
	}()
	c.conn.SetReadLimit(65536)
	_ = c.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		return nil
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
		c.handleMessage(data)
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) handleMessage(data []byte) {
	var msg models.WSMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return
	}

	switch msg.Type {
	case "ping":
		pong, _ := json.Marshal(models.WSMessage{Type: "pong"})
		c.send <- pong

	case "chat.message":
		var p models.ChatPayload
		b, _ := json.Marshal(msg.Payload)
		if json.Unmarshal(b, &p) != nil || p.Content == "" {
			return
		}
		if len(p.Content) > 4000 {
			return
		}
		saved, err := c.hub.chat.SaveMessage(c.ctx, c.roomID, c.userID, p.Content, p.ReplyTo)
		if err != nil {
			log.Printf("chat save error: %v", err)
			return
		}
		out, _ := json.Marshal(models.WSMessage{Type: "chat.message", Payload: saved})
		c.hub.broadcast <- roomMessage{roomSlug: c.roomSlug, data: out}

	case "chat.typing":
		out, _ := json.Marshal(models.WSMessage{
			Type: "chat.typing",
			Payload: map[string]interface{}{"user_id": c.userID, "display_name": c.displayName},
		})
		c.hub.broadcast <- roomMessage{roomSlug: c.roomSlug, data: out, sender: c}

	case "webrtc.offer", "webrtc.answer", "webrtc.ice", "media.mute", "media.screen":
		b, _ := json.Marshal(msg)
		var p models.WebRTCPayload
		pb, _ := json.Marshal(msg.Payload)
		if json.Unmarshal(pb, &p) == nil && p.To != "" {
			// Inject sender for recipient
			var enriched map[string]interface{}
			_ = json.Unmarshal(b, &enriched)
			if payload, ok := enriched["payload"].(map[string]interface{}); ok {
				payload["from"] = c.userID
				b, _ = json.Marshal(enriched)
			}
			c.relayTo(p.To, b)
		} else {
			c.hub.broadcast <- roomMessage{roomSlug: c.roomSlug, data: b, sender: c}
		}
	}
}

func (c *Client) relayTo(userID string, data []byte) {
	c.hub.mu.RLock()
	defer c.hub.mu.RUnlock()
	for client := range c.hub.rooms[c.roomSlug] {
		if client.userID == userID {
			select {
			case client.send <- data:
			default:
			}
			return
		}
	}
}
