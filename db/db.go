// Placeholder for database logic (SQLite setup, migrations, etc.)
package db

import (
	"crypto/rand"
	"database/sql"
	"log"
	"math/big"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

var DB *sql.DB

func InitDB(dataSourceName string) {
	var err error
	DB, err = sql.Open("sqlite3", dataSourceName)
	if err != nil {
		log.Fatal(err)
	}
	if err = DB.Ping(); err != nil {
		log.Fatal(err)
	}
	createTables()
	ensureAdminUser()
}

func createTables() {
	userTable := `CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		is_admin BOOLEAN NOT NULL DEFAULT 0
	);`
	_, err := DB.Exec(userTable)
	if err != nil {
		log.Fatal(err)
	}

	// Add radarr_instances table
	radarrTable := `CREATE TABLE IF NOT EXISTS radarr_instances (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		url TEXT NOT NULL,
		api_key TEXT NOT NULL
	);`
	_, err = DB.Exec(radarrTable)
	if err != nil {
		log.Fatal(err)
	}

	// Add user_swipes table
	userSwipesTable := `CREATE TABLE IF NOT EXISTS user_swipes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		instance_id INTEGER NOT NULL,
		movie_id INTEGER NOT NULL,
		swipe TEXT NOT NULL,
		UNIQUE(user_id, instance_id, movie_id)
	);`
	_, err = DB.Exec(userSwipesTable)
	if err != nil {
		log.Fatal(err)
	}

	// Add movies table
	movieTable := `CREATE TABLE IF NOT EXISTS movies (
		id INTEGER PRIMARY KEY,
		instance_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		year INTEGER,
		overview TEXT,
		poster TEXT,
		imdb_id TEXT,
		runtime INTEGER,
		genre TEXT,
		cover_image BLOB
	);`
	_, err = DB.Exec(movieTable)
	if err != nil {
		log.Fatal(err)
	}
}

func ensureAdminUser() {
	var count int
	err := DB.QueryRow("SELECT COUNT(*) FROM users WHERE is_admin = 1").Scan(&count)
	if err != nil {
		log.Fatal(err)
	}
	if count == 0 {
		username := "admin"
		password := randomPassword(10)
		hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		_, err := DB.Exec("INSERT INTO users (username, password_hash, is_admin) VALUES (?, ?, 1)", username, string(hash))
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("Admin user created. Username: %s Password: %s", username, password)
	}
}

func randomPassword(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := range result {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		result[i] = chars[n.Int64()]
	}
	return string(result)
}
