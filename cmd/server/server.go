package main

import (
	"log"
	"net/http"
	"tindarr/db"
	"tindarr/handlers"
)

func main() {
	db.InitDB("tindarr.db")

	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handlers.LoginPost(w, r)
		} else {
			handlers.LoginPage(w, r)
		}
	})

	http.HandleFunc("/admin", handlers.AdminDashboard)
	http.HandleFunc("/admin/users", handlers.UsersPage)
	http.HandleFunc("/admin/users/create", handlers.CreateUser)
	http.HandleFunc("/admin/users/delete", handlers.DeleteUser)
	http.HandleFunc("/admin/users/update", handlers.UpdateUser)
	http.HandleFunc("/admin/radarr", handlers.RadarrPage)
	http.HandleFunc("/admin/radarr/create", handlers.CreateRadarr)
	http.HandleFunc("/admin/radarr/delete", handlers.DeleteRadarr)
	http.HandleFunc("/admin/radarr/update", handlers.UpdateRadarr)
	http.HandleFunc("/admin/radarr/test", handlers.TestRadarrConnection)
	http.HandleFunc("/admin/radarr/load-movies", handlers.LoadMoviesFromRadarr)
	http.HandleFunc("/admin/instance-dashboard", handlers.InstanceDashboard)
	http.HandleFunc("/logout", handlers.Logout)
	http.HandleFunc("/user", handlers.UserDashboard)
	http.HandleFunc("/user/select-instance", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handlers.UserSelectInstancePost(w, r)
		} else {
			handlers.UserSelectInstancePage(w, r)
		}
	})
	http.HandleFunc("/user/swipe", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handlers.UserSwipePost(w, r)
		} else {
			handlers.UserSwipePage(w, r)
		}
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		userID, _ := handlers.GetUserID(r)
		if userID == 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if handlers.IsAdmin(r) {
			http.Redirect(w, r, "/admin", http.StatusSeeOther)
		} else {
			http.Redirect(w, r, "/user", http.StatusSeeOther)
		}
	})

	http.HandleFunc("/admin/populate-images", handlers.PopulateImagesHandler)

	log.Println("Starting Tindarr server on :8080...")
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
