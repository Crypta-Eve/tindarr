package handlers

import (
	"database/sql"
	"encoding/base64"
	"html/template"
	"log"
	"net/http"
	"tindarr/db"
	"tindarr/models"
)

var userDashboardTmpl = template.Must(template.ParseFiles("templates/base.templ", "templates/user_dashboard.templ"))
var userSelectInstanceTmpl = template.Must(template.ParseFiles("templates/base.templ", "templates/user_select_instance.templ"))
var userSwipeTmpl = template.Must(template.ParseFiles("templates/base.templ", "templates/user_swipe.templ"))

type Movie struct {
	ID         int
	Title      string
	Year       int
	Overview   string
	Poster     string
	ImdbID     string
	Runtime    int    // in minutes
	Genre      string // comma-separated or single string
	CoverImage []byte // cover image data, if present
}

type InstanceProgress struct {
	Instance models.RadarrInstance
	Swiped   int
	Total    int
	Percent  int // 0-100
}

func requireUserSession(w http.ResponseWriter, r *http.Request) (int, bool) {
	userID, ok := GetUserID(r)
	if !ok || userID == 0 {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return 0, false
	}
	return userID, true
}

func UserDashboard(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserSession(w, r)
	if !ok {
		return
	}
	// List available Radarr instances for selection
	rows, err := db.DB.Query("SELECT id, name, url FROM radarr_instances")
	if err != nil {
		userDashboardTmpl.Execute(w, struct {
			Username string
			IsAdmin  bool
			Progress []InstanceProgress
		}{
			Username: getUsername(r),
			IsAdmin:  IsAdmin(r),
			Progress: []InstanceProgress{},
		})
		return
	}
	defer rows.Close()
	var progressList []InstanceProgress
	for rows.Next() {
		var inst models.RadarrInstance
		rows.Scan(&inst.ID, &inst.Name, &inst.URL)
		var total, swiped int
		db.DB.QueryRow("SELECT COUNT(*) FROM movies WHERE instance_id = ?", inst.ID).Scan(&total)
		db.DB.QueryRow("SELECT COUNT(*) FROM user_swipes WHERE user_id = ? AND instance_id = ?", userID, inst.ID).Scan(&swiped)
		percent := 0
		if total > 0 {
			percent = int(float64(swiped) / float64(total) * 100)
		}
		progressList = append(progressList, InstanceProgress{
			Instance: inst,
			Swiped:   swiped,
			Total:    total,
			Percent:  percent,
		})
	}
	userDashboardTmpl.Execute(w, struct {
		Username string
		IsAdmin  bool
		Progress []InstanceProgress
	}{
		Username: getUsername(r),
		IsAdmin:  IsAdmin(r),
		Progress: progressList,
	})
}

func UserSelectInstancePage(w http.ResponseWriter, r *http.Request) {
	_, ok := requireUserSession(w, r)
	if !ok {
		return
	}
	rows, err := db.DB.Query("SELECT id, name, url FROM radarr_instances")
	if err != nil {
		userSelectInstanceTmpl.Execute(w, struct {
			Username  string
			IsAdmin   bool
			Instances []models.RadarrInstance
		}{
			Username:  getUsername(r),
			IsAdmin:   IsAdmin(r),
			Instances: []models.RadarrInstance{},
		})
		return
	}
	defer rows.Close()
	var instances []models.RadarrInstance
	for rows.Next() {
		var inst models.RadarrInstance
		rows.Scan(&inst.ID, &inst.Name, &inst.URL)
		instances = append(instances, inst)
	}
	userSelectInstanceTmpl.Execute(w, struct {
		Username  string
		IsAdmin   bool
		Instances []models.RadarrInstance
	}{
		Username:  getUsername(r),
		IsAdmin:   IsAdmin(r),
		Instances: instances,
	})
}

func UserSelectInstancePost(w http.ResponseWriter, r *http.Request) {
	_, ok := requireUserSession(w, r)
	if !ok {
		return
	}
	r.ParseForm()
	instanceID := r.FormValue("id")
	sess, _ := GetSession(r)
	sess.Values["radarr_instance_id"] = instanceID
	sess.Save(r, w)
	http.Redirect(w, r, "/user/swipe", http.StatusSeeOther)
}

func UserSwipePage(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserSession(w, r)
	if !ok {
		return
	}
	instanceID, ok := getSelectedRadarrInstanceID(r)
	if !ok {
		http.Redirect(w, r, "/user/select-instance", http.StatusSeeOther)
		return
	}
	// Find a movie the user hasn't swiped on yet
	movie, err := getNextMovieForUser(userID, instanceID)
	if err != nil {
		log.Println(err)
	}
	var coverImageBase64 string
	if movie != nil && len(movie.CoverImage) > 0 {
		coverImageBase64 = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(movie.CoverImage)
	}
	if movie != nil && len(movie.CoverImage) == 0 {
		log.Printf("User %d loaded swipe for movie %d and image was not in DB (using URL: %s)", userID, movie.ID, movie.Poster)
	}
	data := struct {
		Username         string
		IsAdmin          bool
		Movie            *Movie
		CoverImageBase64 template.URL
	}{
		Username:         getUsername(r),
		IsAdmin:          IsAdmin(r),
		Movie:            movie,
		CoverImageBase64: template.URL(coverImageBase64),
	}
	userSwipeTmpl.Execute(w, data)
}

func UserSwipePost(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserSession(w, r)
	if !ok {
		return
	}
	instanceID, ok := getSelectedRadarrInstanceID(r)
	if !ok {
		http.Redirect(w, r, "/user/select-instance", http.StatusSeeOther)
		return
	}
	r.ParseForm()
	movieID := r.FormValue("movie_id")
	swipe := r.FormValue("swipe")
	// Store swipe in DB
	_, _ = db.DB.Exec("INSERT INTO user_swipes (user_id, instance_id, movie_id, swipe) VALUES (?, ?, ?, ?)", userID, instanceID, movieID, swipe)
	http.Redirect(w, r, "/user/swipe", http.StatusSeeOther)
}

func getNextMovieForUser(userID int, instanceID string) (*Movie, error) {
	// Fetch one random movie the user hasn't swiped on
	row := db.DB.QueryRow(`
		SELECT id, title, year, overview, poster, imdb_id, runtime, genre, cover_image
		FROM movies m
		WHERE m.instance_id = ?
		AND NOT EXISTS (
			SELECT 1 FROM user_swipes us WHERE us.user_id = ? AND us.instance_id = ? AND us.movie_id = m.id
		)
		ORDER BY RANDOM() LIMIT 1
	`, instanceID, userID, instanceID)
	var m Movie
	err := row.Scan(&m.ID, &m.Title, &m.Year, &m.Overview, &m.Poster, &m.ImdbID, &m.Runtime, &m.Genre, &m.CoverImage)
	if err == nil {
		return &m, nil
	}
	if err == sql.ErrNoRows {
		return nil, nil // No more movies
	}
	return nil, err
}

func getSelectedRadarrInstanceID(r *http.Request) (string, bool) {
	sess, _ := GetSession(r)
	id, ok := sess.Values["radarr_instance_id"].(string)
	return id, ok
}
