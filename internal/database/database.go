// Package database ouvre la base SQLite et crée le schéma.
package database

import (
	"database/sql"

	_ "modernc.org/sqlite" // driver SQLite (pur Go)
)

const driverName = "sqlite"

const schema = `
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS artists (
	id    INTEGER PRIMARY KEY AUTOINCREMENT,
	name  TEXT NOT NULL,
	genre TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS venues (
	id      INTEGER PRIMARY KEY AUTOINCREMENT,
	name    TEXT NOT NULL,
	city    TEXT NOT NULL,
	country TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS concerts (
	id        INTEGER PRIMARY KEY AUTOINCREMENT,
	date      TEXT NOT NULL,
	artist_id INTEGER NOT NULL REFERENCES artists(id),
	venue_id  INTEGER NOT NULL REFERENCES venues(id)
);`

// Open ouvre la base, crée les tables si besoin et les remplit si elle est vide.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open(driverName, path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // une seule connexion : simple et sûr avec SQLite

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	if err := seed(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
