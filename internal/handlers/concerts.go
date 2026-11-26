package handlers

import (
	"strconv"
	"strings"
	"time"

	"concerts/internal/models"

	"github.com/gofiber/fiber/v2"
)

const concertSelect = `
	SELECT c.id, c.date, a.name, v.name, v.city, v.country
	FROM concerts c
	JOIN artists a ON a.id = c.artist_id
	JOIN venues  v ON v.id = c.venue_id`

// queryConcerts exécute concertSelect + une clause WHERE optionnelle, triée par date.
// Utilisée aussi par GetArtistConcerts (artists.go).
func (h *Handler) queryConcerts(where string, args ...any) ([]models.ConcertDetail, error) {
	rows, err := h.DB.Query(concertSelect+where+` ORDER BY c.date, c.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []models.ConcertDetail{} // [] et pas null en JSON
	for rows.Next() {
		var d models.ConcertDetail
		if err := rows.Scan(&d.ID, &d.Date, &d.Artist, &d.Venue, &d.City, &d.Country); err != nil {
			return nil, err
		}
		result = append(result, d)
	}
	return result, rows.Err()
}

// GET /concerts          → tous les concerts
// GET /concerts?city=X   → filtrés par ville
func (h *Handler) ListConcerts(c *fiber.Ctx) error {
	var (
		result []models.ConcertDetail
		err    error
	)
	if city := strings.TrimSpace(c.Query("city")); city != "" {
		result, err = h.queryConcerts(` WHERE v.city = ? COLLATE NOCASE`, city)
	} else {
		result, err = h.queryConcerts("")
	}
	if err != nil {
		return serverError(c, err)
	}
	return c.JSON(result)
}

func (h *Handler) GetConcert(c *fiber.Ctx) error {
	result, err := h.queryConcerts(` WHERE c.id = ?`, c.Params("id"))
	if err != nil {
		return serverError(c, err)
	}
	if len(result) == 0 {
		return jsonError(c, fiber.StatusNotFound, "concert introuvable")
	}
	return c.JSON(result[0])
}

func (h *Handler) CreateConcert(c *fiber.Ctx) error {
	var co models.Concert
	if err := c.BodyParser(&co); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "JSON invalide")
	}
	if _, err := time.Parse("2006-01-02", co.Date); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "date invalide (format AAAA-MM-JJ)")
	}

	ok, err := h.exists("artists", co.ArtistID)
	if err != nil {
		return serverError(c, err)
	}
	if !ok {
		return jsonError(c, fiber.StatusBadRequest, "artist_id inconnu")
	}
	ok, err = h.exists("venues", co.VenueID)
	if err != nil {
		return serverError(c, err)
	}
	if !ok {
		return jsonError(c, fiber.StatusBadRequest, "venue_id inconnu")
	}

	res, err := h.DB.Exec(`INSERT INTO concerts (date, artist_id, venue_id) VALUES (?, ?, ?)`,
		co.Date, co.ArtistID, co.VenueID)
	if err != nil {
		return serverError(c, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return serverError(c, err)
	}
	co.ID = strconv.FormatInt(id, 10)
	return c.Status(fiber.StatusCreated).JSON(co)
}

func (h *Handler) DeleteConcert(c *fiber.Ctx) error {
	return h.deleteByID(c, "concerts", "concert")
}
