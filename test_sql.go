package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "users-info.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (name TEXT, password TEXT)`)
	if err != nil {
		log.Fatal(err)
	}

	var passw, name string
	fmt.Print("Insert nickname: ")
	fmt.Scan(&name)
	fmt.Print("Insert passw: ")
	fmt.Scan(&passw)

	_, err = db.Exec(`INSERT INTO users (name, password) VALUES (?, ?)`, name, passw)
	_, err = db.Exec(`INSERT INTO users (name, password) VALUES (?, ?)`, "glib", "skeboba")
	rows, err := db.Query(`SELECT name, password FROM users`)

	users := make(map[string]string)

	for rows.Next() {
		var name, password string
		err := rows.Scan(&name, &password)
		if err != nil {
			log.Fatal(err)
		}
		users[name] = password
	}
	fmt.Println(users)
}
