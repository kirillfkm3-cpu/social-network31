package handlers

import (
	"database/sql"; "encoding/json"; "io"; "net/http"; "os"; "path/filepath"
	"github.com/google/uuid"; "backend/pkg/auth"; "backend/pkg/models"
)

type PostHandler struct { DB *sql.DB }

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.GetSession(r); r.ParseMultipartForm(10 << 20)
	content := r.FormValue("content"); privacy := r.FormValue("privacy"); var img string
	f, header, e := r.FormFile("image")
	if e == nil && header != nil { defer f.Close(); ext := filepath.Ext(header.Filename)
		if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" {
			fn := uuid.New().String() + ext; p := filepath.Join("uploads", fn); os.MkdirAll("uploads", 0755)
			dst, _ := os.Create(p); defer dst.Close(); f.Seek(0, 0); io.Copy(dst, f); img = "/uploads/" + fn } }
	p := models.Post{ID: uuid.New().String(), UserID: uid, Content: content, Image: img, Privacy: privacy}
	h.DB.Exec("INSERT INTO posts (id,user_id,content,image,privacy) VALUES (?,?,?,?,?)", p.ID, p.UserID, p.Content, p.Image, p.Privacy)
	w.WriteHeader(http.StatusCreated); json.NewEncoder(w).Encode(p)
}

func (h *PostHandler) GetPosts(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.GetSession(r)
	rows, _ := h.DB.Query("SELECT p.id,p.user_id,p.content,p.image,p.privacy,p.created_at,u.first_name,u.last_name,u.avatar,u.nickname FROM posts p JOIN users u ON p.user_id=u.id WHERE p.privacy='public' OR (p.privacy='almost_private' AND p.user_id IN (SELECT following_id FROM follows WHERE follower_id=? AND status='accepted')) OR (p.privacy='private' AND p.user_id=?) ORDER BY p.created_at DESC", uid, uid)
	defer rows.Close(); var posts []models.Post
	for rows.Next() { var p models.Post; var fn, ln, av, nk sql.NullString; rows.Scan(&p.ID, &p.UserID, &p.Content, &p.Image, &p.Privacy, &p.CreatedAt, &fn, &ln, &av, &nk); posts = append(posts, p) }
	json.NewEncoder(w).Encode(posts)
}

func (h *PostHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	uid, _ := auth.GetSession(r); var req struct { PostID, GroupID, Content, Image string }
	json.NewDecoder(r.Body).Decode(&req); c := models.Comment{ID: uuid.New().String(), PostID: req.PostID, GroupID: req.GroupID, UserID: uid, Content: req.Content, Image: req.Image}
	h.DB.Exec("INSERT INTO comments (id,post_id,group_id,user_id,content,image) VALUES (?,?,?,?,?,?)", c.ID, c.PostID, c.GroupID, c.UserID, c.Content, c.Image)
	w.WriteHeader(http.StatusCreated); json.NewEncoder(w).Encode(c)
}