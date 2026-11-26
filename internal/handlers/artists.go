package handlers

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"concerts/internal/models"

	"github.com/gofiber/fiber/v2"
)

func (h *Handler) ListArtists(c *fiber.Ctx) error {
	rows, err := h.DB.Query(`SELECT id, name, genre FROM artists ORDER BY name`)
	if err != nil {
		return serverError(c, err)
	}
	defer rows.Close()

	result := []models.Artist{} // [] et pas null en JSON
	for rows.Next() {
		var a models.Artist
		if err := rows.Scan(&a.ID, &a.Name, &a.Genre); err != nil {
			return serverError(c, err)
		}
		result = append(result, a)
	}
	if err := rows.Err(); err != nil {
		return serverError(c, err)
	}
	return c.JSON(result)
}

func (h *Handler) GetArtist(c *fiber.Ctx) error {
	var a models.Artist
	err := h.DB.QueryRow(`SELECT id, name, genre FROM artists WHERE id = ?`, c.Params("id")).
		Scan(&a.ID, &a.Name, &a.Genre)
	if errors.Is(err, sql.ErrNoRows) {
		return jsonError(c, fiber.StatusNotFound, "artiste introuvable")
	}
	if err != nil {
		return serverError(c, err)
	}
	return c.JSON(a)
}

func (h *Handler) GetArtistConcerts(c *fiber.Ctx) error {
	id := c.Params("id")
	ok, err := h.exists("artists", id)
	if err != nil {
		return serverError(c, err)
	}
	if !ok {
		return jsonError(c, fiber.StatusNotFound, "artiste introuvable")
	}
	result, err := h.queryConcerts(` WHERE c.artist_id = ?`, id)
	if err != nil {
		return serverError(c, err)
	}
	return c.JSON(result)
}

func (h *Handler) CreateArtist(c *fiber.Ctx) error {
	var a models.Artist
	if err := c.BodyParser(&a); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "JSON invalide")
	}
	a.Name = strings.TrimSpace(a.Name)
	a.Genre = strings.TrimSpace(a.Genre)
	if a.Name == "" {
		return jsonError(c, fiber.StatusBadRequest, "le nom est obligatoire")
	}

	res, err := h.DB.Exec(`INSERT INTO artists (name, genre) VALUES (?, ?)`, a.Name, a.Genre)
	if err != nil {
		return serverError(c, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return serverError(c, err)
	}
	a.ID = strconv.FormatInt(id, 10)
	return c.Status(fiber.StatusCreated).JSON(a)
}

func (h *Handler) DeleteArtist(c *fiber.Ctx) error {
	n, err := h.countConcerts("artist_id", c.Params("id"))
	if err != nil {
		return serverError(c, err)
	}
	if n > 0 {
		return jsonError(c, fiber.StatusConflict, "impossible : cet artiste a des concerts")
	}
	return h.deleteByID(c, "artists", "artiste")
}
