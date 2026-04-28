package handlers

import (
	"database/sql"; "encoding/json"; "net/http"
	"github.com/google/uuid"; "backend/pkg/auth"; "backend/pkg/models"; "backend/pkg/websocket"
)

type ChatHandler struct { DB *sql.DB; Hub *websocket.Hub }

func (h *ChatHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.GetSession(r); var m models.Message; json.NewDecoder(r.Body).Decode(&m)
	m.ID = uuid.New().String(); m.SenderID = uid
	h.DB.Exec("INSERT INTO messages (id,sender_id,receiver_id,group_id,content) VALUES (?,?,?,?,?)", m.ID, m.SenderID, m.ReceiverID, m.GroupID, m.Content)
	h.Hub.Broadcast <- &websocket.Message{Type: "message", SenderID: m.SenderID, ReceiverID: m.ReceiverID, GroupID: m.GroupID, Content: m.Content}
	w.WriteHeader(http.StatusCreated); json.NewEncoder(w).Encode(m)
}

func (h *ChatHandler) GetMessages(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.GetSession(r); oid := r.URL.Query().Get("with"); gid := r.URL.Query().Get("group")
	var rows *sql.Rows; var err error
	if gid != "" { rows, err = h.DB.Query("SELECT id,sender_id,receiver_id,group_id,content,created_at FROM messages WHERE group_id=? ORDER BY created_at ASC", gid)
	} else { rows, err = h.DB.Query("SELECT id,sender_id,receiver_id,group_id,content,created_at FROM messages WHERE (sender_id=? AND receiver_id=?) OR (sender_id=? AND receiver_id=?) ORDER BY created_at ASC", uid, oid, oid, uid) }
	if err != nil { http.Error(w, "Query failed", http.StatusInternalServerError); return }
	defer rows.Close(); var msgs []models.Message
	for rows.Next() { var m models.Message; rows.Scan(&m.ID, &m.SenderID, &m.ReceiverID, &m.GroupID, &m.Content, &m.CreatedAt); msgs = append(msgs, m) }
	json.NewEncoder(w).Encode(msgs)
}