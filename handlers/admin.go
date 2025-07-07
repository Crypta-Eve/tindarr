package handlers

import (
	"encoding/json"
	"html/template"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"tindarr/db"
	"tindarr/models"

	"golang.org/x/crypto/bcrypt"
)

var adminTmpl = template.Must(template.ParseFiles("templates/base.templ", "templates/admin.templ"))
var usersTmpl = template.Must(template.ParseFiles("templates/base.templ", "templates/users.templ"))
var radarrTmpl = template.Must(template.ParseFiles("templates/base.templ", "templates/radarr.templ"))
var instanceDashTmpl = template.Must(template.ParseFiles("templates/base.templ", "templates/instance_dashboard.templ"))

func AdminDashboard(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	// List all Radarr instances for dashboard
	rows, err := db.DB.Query("SELECT id, name, url FROM radarr_instances")
	instances := []models.RadarrInstance{}
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var inst models.RadarrInstance
			rows.Scan(&inst.ID, &inst.Name, &inst.URL)
			instances = append(instances, inst)
		}
	}
	data := struct {
		Username  string
		IsAdmin   bool
		Instances []models.RadarrInstance
	}{
		Username:  getUsername(r),
		IsAdmin:   true,
		Instances: instances,
	}
	adminTmpl.Execute(w, data)
}

func UsersPage(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	rows, err := db.DB.Query("SELECT id, username, is_admin FROM users")
	if err != nil {
		usersTmpl.Execute(w, []models.User{})
		return
	}
	defer rows.Close()
	var users []models.User
	for rows.Next() {
		var u models.User
		rows.Scan(&u.ID, &u.Username, &u.IsAdmin)
		users = append(users, u)
	}
	data := struct {
		Username string
		IsAdmin  bool
		Users    []models.User
	}{
		Username: getUsername(r),
		IsAdmin:  true,
		Users:    users,
	}
	usersTmpl.Execute(w, data)
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	r.ParseForm()
	username := r.FormValue("username")
	password := r.FormValue("password")
	isAdmin := r.FormValue("is_admin") == "on"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	_, err := db.DB.Exec("INSERT INTO users (username, password_hash, is_admin) VALUES (?, ?, ?)", username, string(hash), isAdmin)
	if err != nil {
		// handle error (e.g. duplicate username)
	}
	http.Redirect(w, r, "/admin/users", http.StatusSeeOther)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	id := r.URL.Query().Get("id")
	_, _ = db.DB.Exec("DELETE FROM users WHERE id = ?", id)
	http.Redirect(w, r, "/admin/users", http.StatusSeeOther)
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	r.ParseForm()
	id := r.FormValue("id")
	username := r.FormValue("username")
	isAdmin := r.FormValue("is_admin") == "on"
	_, _ = db.DB.Exec("UPDATE users SET username = ?, is_admin = ? WHERE id = ?", username, isAdmin, id)
	http.Redirect(w, r, "/admin/users", http.StatusSeeOther)
}

func RadarrPage(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	rows, err := db.DB.Query("SELECT id, name, url, api_key FROM radarr_instances")
	if err != nil {
		radarrTmpl.Execute(w, []models.RadarrInstance{})
		return
	}
	defer rows.Close()
	var instances []models.RadarrInstance
	for rows.Next() {
		var inst models.RadarrInstance
		rows.Scan(&inst.ID, &inst.Name, &inst.URL, &inst.APIKey)
		instances = append(instances, inst)
	}
	data := struct {
		Username  string
		IsAdmin   bool
		Instances []models.RadarrInstance
	}{
		Username:  getUsername(r),
		IsAdmin:   true,
		Instances: instances,
	}
	radarrTmpl.Execute(w, data)
}

func CreateRadarr(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	r.ParseForm()
	name := r.FormValue("name")
	url := r.FormValue("url")
	apiKey := r.FormValue("api_key")
	_, err := db.DB.Exec("INSERT INTO radarr_instances (name, url, api_key) VALUES (?, ?, ?)", name, url, apiKey)
	if err != nil {
		// handle error
	}
	http.Redirect(w, r, "/admin/radarr", http.StatusSeeOther)
}

func DeleteRadarr(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	id := r.URL.Query().Get("id")
	_, _ = db.DB.Exec("DELETE FROM radarr_instances WHERE id = ?", id)
	http.Redirect(w, r, "/admin/radarr", http.StatusSeeOther)
}

func UpdateRadarr(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	r.ParseForm()
	id := r.FormValue("id")
	name := r.FormValue("name")
	url := r.FormValue("url")
	apiKey := r.FormValue("api_key")
	_, _ = db.DB.Exec("UPDATE radarr_instances SET name = ?, url = ?, api_key = ? WHERE id = ?", name, url, apiKey, id)
	http.Redirect(w, r, "/admin/radarr", http.StatusSeeOther)
}

func TestRadarrConnection(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id := r.URL.Query().Get("id")
	var inst models.RadarrInstance
	err := db.DB.QueryRow("SELECT id, name, url, api_key FROM radarr_instances WHERE id = ?", id).Scan(&inst.ID, &inst.Name, &inst.URL, &inst.APIKey)
	if err != nil {
		http.Error(w, "Instance not found", http.StatusNotFound)
		return
	}
	client := &http.Client{}
	req, err := http.NewRequest("GET", inst.URL+"/ping", nil)
	log.Println("Test Ping: " + inst.URL + "/ping")
	if err != nil {
		log.Println(err)
		http.Error(w, "Request error", http.StatusInternalServerError)
		return
	}
	req.Header.Set("X-Api-Key", inst.APIKey)
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "Connection failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	_ = json.Unmarshal(body, &result)
	if resp.StatusCode == 200 {
		w.Write([]byte("Success: Radarr instance is reachable."))
	} else {
		w.Write([]byte("Failed: " + string(body)))
		log.Println(strconv.Itoa(resp.StatusCode) + " _ " + string(body))
	}
}

func LoadMoviesFromRadarr(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id := r.URL.Query().Get("id")
	var url, apiKey string
	err := db.DB.QueryRow("SELECT url, api_key FROM radarr_instances WHERE id = ?", id).Scan(&url, &apiKey)
	if err != nil {
		http.Error(w, "Instance not found", http.StatusNotFound)
		return
	}
	client := &http.Client{}
	req, _ := http.NewRequest("GET", url+"/api/v3/movie", nil)
	req.Header.Set("X-Api-Key", apiKey)
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "Failed to fetch movies", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var movies []struct {
		ID       int      `json:"id"`
		Title    string   `json:"title"`
		Year     int      `json:"year"`
		Overview string   `json:"overview"`
		ImdbID   string   `json:"imdbId"`
		Runtime  int      `json:"runtime"`
		Genres   []string `json:"genres"`
		Images   []struct {
			CoverType string `json:"coverType"`
			RemoteUrl string `json:"remoteUrl"`
		} `json:"images"`
	}
	_ = json.Unmarshal(body, &movies)
	for _, m := range movies {
		poster := ""
		for _, img := range m.Images {
			if img.CoverType == "poster" {
				poster = img.RemoteUrl
				break
			}
		}
		genreStr := ""
		if len(m.Genres) > 0 {
			genreStr = m.Genres[0]
			for i := 1; i < len(m.Genres); i++ {
				genreStr += ", " + m.Genres[i]
			}
		}
		// Download poster image and store as blob
		var coverImage []byte
		if poster != "" {
			resp, err := http.Get(poster)
			if err == nil {
				coverImage, _ = io.ReadAll(resp.Body)
				resp.Body.Close()
			}
		}
		_, _ = db.DB.Exec("INSERT OR REPLACE INTO movies (id, instance_id, title, year, overview, poster, imdb_id, runtime, genre, cover_image) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", m.ID, id, m.Title, m.Year, m.Overview, poster, m.ImdbID, m.Runtime, genreStr, coverImage)
	}
	http.Redirect(w, r, "/admin/radarr?id="+id, http.StatusSeeOther)
}

func InstanceDashboard(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	instanceIDStr := r.URL.Query().Get("id")
	instanceID, err := strconv.Atoi(instanceIDStr)
	if err != nil {
		http.Error(w, "Invalid instance ID", http.StatusBadRequest)
		return
	}
	// Get instance
	var instance models.RadarrInstance
	err = db.DB.QueryRow("SELECT id, name, url FROM radarr_instances WHERE id = ?", instanceID).Scan(&instance.ID, &instance.Name, &instance.URL)
	if err != nil {
		http.Error(w, "Instance not found", http.StatusNotFound)
		return
	}
	// Get all non-admin users
	userRows, err := db.DB.Query("SELECT id, username FROM users WHERE is_admin = 0")
	if err != nil {
		http.Error(w, "DB error", http.StatusInternalServerError)
		return
	}
	defer userRows.Close()
	var users []models.User
	for userRows.Next() {
		var u models.User
		userRows.Scan(&u.ID, &u.Username)
		users = append(users, u)
	}
	// Get all movies for this instance
	movieRows, err := db.DB.Query("SELECT id, title, year, imdb_id FROM movies WHERE instance_id = ?", instanceID)
	if err != nil {
		http.Error(w, "DB error", http.StatusInternalServerError)
		return
	}
	defer movieRows.Close()

	type Movie struct {
		ID     int
		Title  string
		Year   int
		ImdbID string
	}
	var movies []Movie
	for movieRows.Next() {
		var m Movie
		movieRows.Scan(&m.ID, &m.Title, &m.Year, &m.ImdbID)
		movies = append(movies, m)
	}
	// Build swipe map: swipes[userID][movieID] = "yes"/"no"/""
	swipes := map[int]map[int]string{}
	for _, u := range users {
		swipes[u.ID] = map[int]string{}
	}
	swipeRows, err := db.DB.Query("SELECT user_id, movie_id, swipe FROM user_swipes WHERE instance_id = ?", instanceID)
	if err == nil {
		defer swipeRows.Close()
		for swipeRows.Next() {
			var userID, movieID int
			var swipe string
			swipeRows.Scan(&userID, &movieID, &swipe)
			swipes[userID][movieID] = swipe
		}
	}
	// Precompute movies with swipes
	type MovieWithSwipes struct {
		ID     int
		Title  string
		Year   int
		ImdbID string
		Swipes map[int]string // userID -> swipe
	}
	var moviesWithSwipes []MovieWithSwipes
	for _, m := range movies {
		movieSwipes := MovieWithSwipes{
			ID:     m.ID,
			Title:  m.Title,
			Year:   m.Year,
			ImdbID: m.ImdbID,
			Swipes: map[int]string{},
		}
		for _, u := range users {
			movieSwipes.Swipes[u.ID] = swipes[u.ID][m.ID]
		}
		moviesWithSwipes = append(moviesWithSwipes, movieSwipes)
	}
	data := struct {
		Instance models.RadarrInstance
		Users    []models.User
		Movies   []MovieWithSwipes
		Username string
		IsAdmin  bool
	}{
		Username: getUsername(r),
		IsAdmin:  true,
		Instance: instance,
		Users:    users,
		Movies:   moviesWithSwipes,
	}

	err = instanceDashTmpl.Execute(w, data)
	log.Println(err)
}

func getUsername(r *http.Request) string {
	sess, _ := GetSession(r)
	if v, ok := sess.Values["user_id"]; ok {
		var username string
		err := db.DB.QueryRow("SELECT username FROM users WHERE id = ?", v).Scan(&username)
		if err == nil {
			return username
		}
	}
	return ""
}

// Configurable concurrency for image population
const imagePopulateConcurrency = 10

// PopulateMovieImages downloads and stores cover images for movies missing them
func PopulateMovieImages(instanceID string) {
	log.Printf("Starting image population for instance %s", instanceID)
	rows, err := db.DB.Query("SELECT id, poster FROM movies WHERE instance_id = ? AND (cover_image IS NULL OR length(cover_image) = 0)", instanceID)
	if err != nil {
		log.Printf("DB error: %v", err)
		return
	}
	defer rows.Close()

	type moviePoster struct {
		ID     int
		Poster string
	}
	var movies []moviePoster
	for rows.Next() {
		var m moviePoster
		rows.Scan(&m.ID, &m.Poster)
		if m.Poster != "" {
			movies = append(movies, m)
		}
	}
	total := len(movies)
	log.Printf("%d movies to update", total)
	if total == 0 {
		log.Printf("No movies need image population.")
		return
	}
	ch := make(chan moviePoster, total)
	for _, m := range movies {
		ch <- m
	}
	close(ch)
	var wg sync.WaitGroup
	var completed int64
	for i := 0; i < imagePopulateConcurrency; i++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for m := range ch {
				resp, err := http.Get(m.Poster)
				if err == nil {
					coverImage, _ := io.ReadAll(resp.Body)
					resp.Body.Close()
					_, err2 := db.DB.Exec("UPDATE movies SET cover_image = ? WHERE id = ?", coverImage, m.ID)
					if err2 == nil {
						c := atomic.AddInt64(&completed, 1)
						percent := int(float64(c) / float64(total) * 100)
						log.Printf("[Worker %d] Updated image for movie %d (%d/%d, %d%%)", worker, m.ID, c, total, percent)
					} else {
						log.Printf("[Worker %d] DB update error for movie %d: %v", worker, m.ID, err2)
					}
				} else {
					log.Printf("[Worker %d] Download error for movie %d: %v", worker, m.ID, err)
				}
			}
		}(i)
	}
	wg.Wait()
	log.Printf("Image population complete for instance %s", instanceID)
}

func PopulateImagesHandler(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	id := r.URL.Query().Get("id")
	go PopulateMovieImages(id)
	w.Write([]byte("Image population started in background. Check server logs for progress."))
}
