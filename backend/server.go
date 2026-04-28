package main

import (
	"fmt"; "log"; "net/http"; "os"
	"backend/pkg/db/sqlite"; "backend/pkg/handlers"; "backend/pkg/websocket"
)

func main() {
	dbp := os.Getenv("DB_PATH"); if dbp == "" { dbp = "/data/social_network.db" }
	db, _ := sqlite.Connect(dbp); defer db.Close()
	sqlite.RunMigrations(db, "/app/pkg/db/migrations/sqlite")
	hub := websocket.NewHub(); go hub.Run()
	uh := &handlers.UserHandler{DB: db}; ph := &handlers.PostHandler{DB: db}
	gh := &handlers.GroupHandler{DB: db}; ch := &handlers.ChatHandler{DB: db, Hub: hub}
	nh := &handlers.NotificationHandler{DB: db}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/register", uh.Register); mux.HandleFunc("/api/login", uh.Login); mux.HandleFunc("/api/logout", uh.Logout)
	mux.HandleFunc("/api/profile", uh.GetProfile); mux.HandleFunc("/api/profile/update", uh.UpdateProfile); mux.HandleFunc("/api/upload/avatar", uh.UploadAvatar)
	mux.HandleFunc("/api/posts", ph.GetPosts); mux.HandleFunc("/api/posts/create", ph.CreatePost); mux.HandleFunc("/api/comments/create", ph.CreateComment)
	mux.HandleFunc("/api/groups", gh.GetGroups); mux.HandleFunc("/api/groups/create", gh.CreateGroup); mux.HandleFunc("/api/groups/join", gh.JoinGroup); mux.HandleFunc("/api/events/create", gh.CreateEvent)
	mux.HandleFunc("/api/chat/send", ch.SendMessage); mux.HandleFunc("/api/chat/messages", ch.GetMessages)
	mux.HandleFunc("/api/notifications", nh.GetNotifications); mux.HandleFunc("/api/notifications/read", nh.MarkRead)
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) { id, ok := getSession(r); if !ok { http.Error(w, "Unauthorized", 401); return }; hub.ServeWS(w, r, id) })
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("/app/uploads"))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "/app/frontend/dist/index.html") })
	fmt.Println("🚀 Server: http://localhost:8080"); log.Fatal(http.ListenAndServe(":8080", cors(mux)))
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*"); w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS"); w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if r.Method == "OPTIONS" { w.WriteHeader(200); return }; next.ServeHTTP(w, r)
	})
}

func getSession(r *http.Request) (string, bool) { c, e := r.Cookie("session"); if e != nil { return "", false }; return c.Value, true }