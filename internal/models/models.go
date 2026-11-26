// Package models contient les structures échangées en JSON par l'API.
package models

type Artist struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Genre string `json:"genre"`
}

type Venue struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	City    string `json:"city"`
	Country string `json:"country"`
}

// Concert : ce que le client envoie pour créer un concert.
type Concert struct {
	ID       string `json:"id"`
	Date     string `json:"date"`
	ArtistID string `json:"artist_id"`
	VenueID  string `json:"venue_id"`
}

// ConcertDetail : un concert avec les noms (résultat d'un JOIN).
type ConcertDetail struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Artist  string `json:"artist"`
	Venue   string `json:"venue"`
	City    string `json:"city"`
	Country string `json:"country"`
}
