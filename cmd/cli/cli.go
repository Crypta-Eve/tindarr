package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"tindarr/db"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	resetAdmin := flag.Bool("reset-admin", false, "Reset the admin password")
	newPassword := flag.String("password", "", "New password for admin (required with --reset-admin)")
	dropTables := flag.Bool("drop-tables", false, "Drop user_swipes and movies tables")
	removeImages := flag.Bool("remove-images", false, "Remove all cover images from the database")
	flag.Parse()

	if *resetAdmin {
		if *newPassword == "" {
			fmt.Println("--password is required with --reset-admin")
			os.Exit(1)
		}
		db.InitDB("tindarr.db")
		hash, _ := bcrypt.GenerateFromPassword([]byte(*newPassword), bcrypt.DefaultCost)
		_, err := db.DB.Exec("UPDATE users SET password_hash = ? WHERE username = 'admin' AND is_admin = 1", string(hash))
		if err != nil {
			log.Fatal("Failed to update admin password:", err)
		}
		fmt.Println("Admin password reset successfully.")
		return
	}

	if *dropTables {
		db.InitDB("tindarr.db")
		_, err := db.DB.Exec("DROP TABLE IF EXISTS user_swipes;")
		if err != nil {
			log.Fatal("Failed to drop user_swipes table:", err)
		}
		_, err = db.DB.Exec("DROP TABLE IF EXISTS movies;")
		if err != nil {
			log.Fatal("Failed to drop movies table:", err)
		}
		fmt.Println("Tables user_swipes and movies dropped successfully.")
		return
	}

	if *removeImages {
		db.InitDB("tindarr.db")
		_, err := db.DB.Exec("UPDATE movies SET cover_image = NULL")
		if err != nil {
			log.Fatal("Failed to remove images:", err)
		}
		fmt.Println("All cover images removed from the database.")
		return
	}

	fmt.Println("No command provided. Use --reset-admin --password <newpassword>, --drop-tables, or --remove-images.")
}
