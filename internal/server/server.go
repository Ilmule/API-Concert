// Package server construit l'application Fiber et déclare toutes les routes.
package server

import (
	"database/sql"

	"concerts/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func New(db *sql.DB) *fiber.App {
	app := fiber.New()
	h := handlers.New(db)

	app.Get("/artists", h.ListArtists)
	app.Get("/artists/:id", h.GetArtist)
	app.Get("/artists/:id/concerts", h.GetArtistConcerts)
	app.Post("/artists", h.CreateArtist)
	app.Delete("/artists/:id", h.DeleteArtist)

	app.Get("/venues", h.ListVenues)
	app.Get("/venues/:id", h.GetVenue)
	app.Post("/venues", h.CreateVenue)
	app.Delete("/venues/:id", h.DeleteVenue)

	app.Get("/concerts", h.ListConcerts)
	app.Get("/concerts/:id", h.GetConcert)
	app.Post("/concerts", h.CreateConcert)
	app.Delete("/concerts/:id", h.DeleteConcert)

	return app
}
