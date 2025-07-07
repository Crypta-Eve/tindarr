package handlers

import (
	"html/template"
	"log"
	"net/http"
	"tindarr/db"
	"tindarr/models"

	"golang.org/x/crypto/bcrypt"
)

var funcMap = template.FuncMap{
	"mul": func(a, b int) int { return a * b },
}

var loginTmpl = template.Must(template.New("base.templ").Funcs(funcMap).ParseFiles("templates/base.templ", "templates/login.templ"))

func LoginPage(w http.ResponseWriter, r *http.Request) {
	err := loginTmpl.Execute(w, nil)
	if err != nil {
		log.Println(err)
	}
}

func LoginPost(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	username := r.FormValue("username")
	password := r.FormValue("password")
	var user models.User
	err := db.DB.QueryRow("SELECT id, username, password_hash, is_admin FROM users WHERE username = ?", username).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.IsAdmin)
	if err != nil {
		loginTmpl.Execute(w, "Invalid username or password")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		loginTmpl.Execute(w, "Invalid username or password")
		return
	}
	_ = SetUserSession(w, r, user.ID, user.IsAdmin)
	if user.IsAdmin {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	} else {
		http.Redirect(w, r, "/user", http.StatusSeeOther)
	}
}

func Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	_ = ClearSession(w, r)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
