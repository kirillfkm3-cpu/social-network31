package handlers

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"backend/pkg/auth"
	"backend/pkg/models"
)

type UserHandler struct {
	DB *sql.DB
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Invalid request"}`, http.StatusBadRequest)
		return
	}

	// Validate input
	if req.Email == "" || req.Password == "" || req.FirstName == "" || req.LastName == "" {
		http.Error(w, `{"error":"Missing required fields"}`, http.StatusBadRequest)
		return
	}

	// Check if email already exists
	var existing string
	err := h.DB.QueryRow("SELECT id FROM users WHERE email = ?", req.Email).Scan(&existing)
	if err == nil {
		http.Error(w, `{"error":"Email already registered"}`, http.StatusConflict)
		return
	}

	// Hash password
	pw, err := auth.HashPassword(req.Password)
	if err != nil {
		http.Error(w, `{"error":"Password hashing failed"}`, http.StatusInternalServerError)
		return
	}

	// Create user
	u := models.User{
		ID:          uuid.New().String(),
		Email:       req.Email,
		Password:    pw,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		DateOfBirth: req.DateOfBirth,
		Avatar:      req.Avatar,
		Nickname:    req.Nickname,
		AboutMe:     req.AboutMe,
	}

	// Insert into database
	_, err = h.DB.Exec(
		"INSERT INTO users (id, email, password, first_name, last_name, date_of_birth, avatar, nickname, about_me) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		u.ID, u.Email, u.Password, u.FirstName, u.LastName, u.DateOfBirth, u.Avatar, u.Nickname, u.AboutMe,
	)
	if err != nil {
		http.Error(w, `{"error":"Database error"}`, http.StatusInternalServerError)
		return
	}

	// Set session and response
	auth.SetSession(w, r, u.ID)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(u)
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Invalid request"}`, http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		http.Error(w, `{"error":"Email and password required"}`, http.StatusBadRequest)
		return
	}

	var u models.User
	err := h.DB.QueryRow(
		"SELECT id, email, password, first_name, last_name, date_of_birth, avatar, nickname, about_me, is_public, created_at FROM users WHERE email = ?",
		req.Email,
	).Scan(&u.ID, &u.Email, &u.Password, &u.FirstName, &u.LastName, &u.DateOfBirth, &u.Avatar, &u.Nickname, &u.AboutMe, &u.IsPublic, &u.CreatedAt)

	if err == sql.ErrNoRows {
		http.Error(w, `{"error":"User not found"}`, http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, `{"error":"Database error"}`, http.StatusInternalServerError)
		return
	}

	if !auth.CheckPassword(req.Password, u.Password) {
		http.Error(w, `{"error":"Invalid password"}`, http.StatusUnauthorized)
		return
	}

	auth.SetSession(w, r, u.ID)
	u.Password = ""
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(u)
}

func (h *UserHandler) Logout(w http.ResponseWriter, r *http.Request) {
	auth.ClearSession(w, r)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Logged out"})
}

func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	id, _ := auth.GetSession(r)
	var u models.User
	err := h.DB.QueryRow(
		"SELECT id, email, first_name, last_name, date_of_birth, avatar, nickname, about_me, is_public, created_at FROM users WHERE id = ?",
		id,
	).Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.DateOfBirth, &u.Avatar, &u.Nickname, &u.AboutMe, &u.IsPublic, &u.CreatedAt)

	if err != nil {
		http.Error(w, `{"error":"Profile not found"}`, http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(u)
}

func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	var u models.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, `{"error":"Invalid request"}`, http.StatusBadRequest)
		return
	}

	id, _ := auth.GetSession(r)
	_, err := h.DB.Exec(
		"UPDATE users SET first_name=?, last_name=?, date_of_birth=?, avatar=?, nickname=?, about_me=?, is_public=? WHERE id=?",
		u.FirstName, u.LastName, u.DateOfBirth, u.Avatar, u.Nickname, u.AboutMe, u.IsPublic, id,
	)

	if err != nil {
		http.Error(w, `{"error":"Update failed"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Profile updated"})
}

func (h *UserHandler) UploadAvatar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, `{"error":"Failed to parse form"}`, http.StatusBadRequest)
		return
	}

	f, header, err := r.FormFile("avatar")
	if err != nil {
		http.Error(w, `{"error":"No file provided"}`, http.StatusBadRequest)
		return
	}
	defer f.Close()

	ext := filepath.Ext(header.Filename)
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" {
		http.Error(w, `{"error":"Invalid file type"}`, http.StatusBadRequest)
		return
	}

	fn := uuid.New().String() + ext
	p := filepath.Join("uploads", fn)
	os.MkdirAll("uploads", 0755)

	dst, err := os.Create(p)
	if err != nil {
		http.Error(w, `{"error":"Failed to save file"}`, http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	f.Seek(0, 0)
	io.Copy(dst, f)

	id, _ := auth.GetSession(r)
	_, err = h.DB.Exec("UPDATE users SET avatar=? WHERE id=?", "/uploads/"+fn, id)
	if err != nil {
		http.Error(w, `{"error":"Failed to update avatar"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"avatar": "/uploads/" + fn})
}