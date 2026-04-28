package auth

import (
	"net/http"
	"github.com/gorilla/sessions"
	"golang.org/x/crypto/bcrypt"
)

var store = sessions.NewCookieStore([]byte("secret-key-change-in-prod"))

func HashPassword(p string) (string, error) {
	b, e := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	return string(b), e
}

func CheckPassword(p, h string) bool {
	return bcrypt.CompareHashAndPassword([]byte(h), []byte(p)) == nil
}

func SetSession(w http.ResponseWriter, r *http.Request, id string) {
	s, _ := store.Get(r, "session")
	s.Values["user_id"] = id
	s.Options = &sessions.Options{Path: "/", MaxAge: 86400 * 7, HttpOnly: true}
	s.Save(r, w)
}

func GetSession(r *http.Request) (string, bool) {
	s, _ := store.Get(r, "session")
	id, ok := s.Values["user_id"].(string)
	return id, ok
}

func ClearSession(w http.ResponseWriter, r *http.Request) {
	s, _ := store.Get(r, "session")
	s.Options.MaxAge = -1
	s.Save(r, w)
}