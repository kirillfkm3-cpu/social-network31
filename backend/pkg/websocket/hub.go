package websocket

import (
	"net/http"
	"sync"
	"github.com/gorilla/websocket"
)

type Hub struct {
	clients    map[string]map[*Client]bool
	Broadcast  chan *Message
	register   chan *Client
	unregister chan *Client
	mutex      sync.RWMutex
}

type Client struct {
	hub *Hub; conn *websocket.Conn; userID string; send chan *Message
}

type Message struct {
	Type, SenderID, ReceiverID, GroupID string; Content interface{}
}

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

func NewHub() *Hub {
	return &Hub{clients: make(map[string]map[*Client]bool), Broadcast: make(chan *Message), register: make(chan *Client), unregister: make(chan *Client)}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.mutex.Lock()
			if _, ok := h.clients[c.userID]; !ok { h.clients[c.userID] = make(map[*Client]bool) }
			h.clients[c.userID][c] = true
			h.mutex.Unlock()
		case c := <-h.unregister:
			h.mutex.Lock()
			if cs, ok := h.clients[c.userID]; ok { delete(cs, c); if len(cs) == 0 { delete(h.clients, c.userID) } }
			h.mutex.Unlock()
			close(c.send)
		case m := <-h.Broadcast:
			h.mutex.RLock()
			if m.ReceiverID != "" { if cs, ok := h.clients[m.ReceiverID]; ok { for c := range cs { select { case c.send <- m: default: close(c.send); delete(cs, c) } } } }
			h.mutex.RUnlock()
		}
	}
}

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request, uid string) {
	conn, _ := upgrader.Upgrade(w, r, nil)
	c := &Client{hub: h, conn: conn, userID: uid, send: make(chan *Message, 256)}
	c.hub.register <- c; go c.writePump(); go c.readPump()
}

func (c *Client) writePump() { defer c.conn.Close(); for m := range c.send { c.conn.WriteJSON(m) } }
func (c *Client) readPump() { defer func() { c.hub.unregister <- c; c.conn.Close() }(); for { var m Message; if c.conn.ReadJSON(&m) != nil { break }; c.hub.Broadcast <- &m } }