// Point d'entrée : ouvre la base, construit le serveur et l'écoute.
package main

import (
	"log"

	"concerts/internal/database"
	"concerts/internal/server"
)

const (
	dbPath = "concerts.db"
	addr   = ":3000"
)

func main() {
	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Fatal(server.New(db).Listen(addr))
}
