package handlers

import (
	"database/sql"; "encoding/json"; "net/http"
	"github.com/google/uuid"; "backend/pkg/auth"; "backend/pkg/models"
)

type GroupHandler struct { DB *sql.DB }

func (h *GroupHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.GetSession(r); var g models.Group; json.NewDecoder(r.Body).Decode(&g)
	g.ID = uuid.New().String(); g.CreatorID = uid
	h.DB.Exec("INSERT INTO groups (id,title,description,creator_id) VALUES (?,?,?,?)", g.ID, g.Title, g.Description, g.CreatorID)
	h.DB.Exec("INSERT INTO group_members (id,group_id,user_id,role,status) VALUES (?,?,?,?,?)", uuid.New().String(), g.ID, uid, "admin", "accepted")
	w.WriteHeader(http.StatusCreated); json.NewEncoder(w).Encode(g)
}

func (h *GroupHandler) GetGroups(w http.ResponseWriter, r *http.Request) {
	rows, _ := h.DB.Query("SELECT id,title,description,creator_id,created_at FROM groups"); defer rows.Close()
	var groups []models.Group
	for rows.Next() { var g models.Group; rows.Scan(&g.ID, &g.Title, &g.Description, &g.CreatorID, &g.CreatedAt); groups = append(groups, g) }
	json.NewEncoder(w).Encode(groups)
}

func (h *GroupHandler) JoinGroup(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.GetSession(r); var req struct { GroupID string }; json.NewDecoder(r.Body).Decode(&req)
	var cid string; h.DB.QueryRow("SELECT creator_id FROM groups WHERE id=?", req.GroupID).Scan(&cid)
	st := "accepted"; if cid != uid { st = "pending" }
	h.DB.Exec("INSERT INTO group_members (id,group_id,user_id,status) VALUES (?,?,?,?)", uuid.New().String(), req.GroupID, uid, st)
	if st == "pending" { h.DB.Exec("INSERT INTO notifications (id,user_id,type,data) VALUES (?,?,?,?)", uuid.New().String(), cid, "group_join_request", req.GroupID) }
	w.WriteHeader(http.StatusOK)
}

func (h *GroupHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var e models.Event; json.NewDecoder(r.Body).Decode(&e); e.ID = uuid.New().String()
	h.DB.Exec("INSERT INTO events (id,group_id,title,description,event_time) VALUES (?,?,?,?,?)", e.ID, e.GroupID, e.Title, e.Description, e.EventTime)
	rows, _ := h.DB.Query("SELECT user_id FROM group_members WHERE group_id=? AND status='accepted'", e.GroupID); defer rows.Close()
	for rows.Next() { var uid string; rows.Scan(&uid); h.DB.Exec("INSERT INTO notifications (id,user_id,type,data) VALUES (?,?,?,?)", uuid.New().String(), uid, "event_created", e.ID) }
	w.WriteHeader(http.StatusCreated); json.NewEncoder(w).Encode(e)
}