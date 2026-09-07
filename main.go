package main

import (
	"log"

	"gitea.kood.tech/alinarebnitskaya/forum/db"
)

func main() {
	database, err := db.OpenDB("forum.db")
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	err = db.CreateTables(database)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Database initialized successfully")
}
