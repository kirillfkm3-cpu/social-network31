package handlers

import (
	"database/sql"; "encoding/json"; "net/http"
	"backend/pkg/auth"; "backend/pkg/models"
)

type NotificationHandler struct { DB *sql.DB }

func (h *NotificationHandler) GetNotifications(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.GetSession(r)
	rows, _ := h.DB.Query("SELECT id,user_id,type,data,is_read,created_at FROM notifications WHERE user_id=? ORDER BY created_at DESC", uid); defer rows.Close()
	var ns []models.Notification
	for rows.Next() { var n models.Notification; rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Data, &n.IsRead, &n.CreatedAt); ns = append(ns, n) }
	json.NewEncoder(w).Encode(ns)
}

func (h *NotificationHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	var req struct { ID string }; json.NewDecoder(r.Body).Decode(&req)
	h.DB.Exec("UPDATE notifications SET is_read=1 WHERE id=?", req.ID); w.WriteHeader(http.StatusOK)
}