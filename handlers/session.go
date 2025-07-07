package handlers

import (
	"net/http"

	"github.com/gorilla/sessions"
)

var store = sessions.NewCookieStore([]byte("super-secret-key"))

func GetSession(r *http.Request) (*sessions.Session, error) {
	return store.Get(r, "tindarr-session")
}

func SetUserSession(w http.ResponseWriter, r *http.Request, userID int, isAdmin bool) error {
	sess, _ := GetSession(r)
	sess.Values["user_id"] = userID
	sess.Values["is_admin"] = isAdmin
	return sess.Save(r, w)
}

func ClearSession(w http.ResponseWriter, r *http.Request) error {
	sess, _ := GetSession(r)
	sess.Options.MaxAge = -1
	return sess.Save(r, w)
}

func GetUserID(r *http.Request) (int, bool) {
	sess, _ := GetSession(r)
	id, ok := sess.Values["user_id"].(int)
	return id, ok
}

func IsAdmin(r *http.Request) bool {
	sess, _ := GetSession(r)
	admin, ok := sess.Values["is_admin"].(bool)
	return ok && admin
}
