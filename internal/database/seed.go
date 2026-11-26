package database

import "database/sql"

// seed remplit la base avec des données fictives, seulement si elle est vide.
func seed(db *sql.DB) error {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM artists`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	_, err := db.Exec(`
	INSERT INTO artists (id, name, genre) VALUES
		(1,  'Stromae', 'Pop'),
		(2,  'Daft Punk', 'Electro'),
		(3,  'Angèle', 'Pop'),
		(4,  'Indochine', 'Rock'),
		(5,  'Aya Nakamura', 'Afropop'),
		(6,  'Justice', 'Electro'),
		(7,  'Christine and the Queens', 'Pop'),
		(8,  'Orelsan', 'Rap'),
		(9,  'Phoenix', 'Indie rock'),
		(10, 'Gims', 'Rap');

	INSERT INTO venues (id, name, city, country) VALUES
		(1, 'Accor Arena', 'Paris', 'France'),
		(2, 'Forest National', 'Bruxelles', 'Belgique'),
		(3, 'Olympia', 'Paris', 'France'),
		(4, 'Halle Tony Garnier', 'Lyon', 'France'),
		(5, 'Ancienne Belgique', 'Bruxelles', 'Belgique'),
		(6, 'Zénith de Lille', 'Lille', 'France'),
		(7, 'Rockhal', 'Esch-sur-Alzette', 'Luxembourg');

	INSERT INTO concerts (date, artist_id, venue_id) VALUES
		('2026-12-05', 1, 1),
		('2026-12-12', 1, 2),
		('2026-12-18', 2, 1),
		('2027-01-20', 3, 2),
		('2027-01-27', 3, 3),
		('2027-02-03', 4, 1),
		('2027-02-10', 4, 4),
		('2027-02-21', 5, 6),
		('2027-03-04', 6, 4),
		('2027-03-11', 6, 7),
		('2027-03-19', 7, 3),
		('2027-04-02', 8, 6),
		('2027-04-15', 9, 5),
		('2027-04-29', 10, 1),
		('2027-05-07', 10, 2);`)
	return err
}
