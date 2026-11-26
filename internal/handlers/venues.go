package handlers

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"concerts/internal/models"

	"github.com/gofiber/fiber/v2"
)

func (h *Handler) ListVenues(c *fiber.Ctx) error {
	rows, err := h.DB.Query(`SELECT id, name, city, country FROM venues ORDER BY city, name`)
	if err != nil {
		return serverError(c, err)
	}
	defer rows.Close()

	result := []models.Venue{}
	for rows.Next() {
		var v models.Venue
		if err := rows.Scan(&v.ID, &v.Name, &v.City, &v.Country); err != nil {
			return serverError(c, err)
		}
		result = append(result, v)
	}
	if err := rows.Err(); err != nil {
		return serverError(c, err)
	}
	return c.JSON(result)
}

func (h *Handler) GetVenue(c *fiber.Ctx) error {
	var v models.Venue
	err := h.DB.QueryRow(`SELECT id, name, city, country FROM venues WHERE id = ?`, c.Params("id")).
		Scan(&v.ID, &v.Name, &v.City, &v.Country)
	if errors.Is(err, sql.ErrNoRows) {
		return jsonError(c, fiber.StatusNotFound, "lieu introuvable")
	}
	if err != nil {
		return serverError(c, err)
	}
	return c.JSON(v)
}

func (h *Handler) CreateVenue(c *fiber.Ctx) error {
	var v models.Venue
	if err := c.BodyParser(&v); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "JSON invalide")
	}
	v.Name = strings.TrimSpace(v.Name)
	v.City = strings.TrimSpace(v.City)
	v.Country = strings.TrimSpace(v.Country)
	if v.Name == "" || v.City == "" || v.Country == "" {
		return jsonError(c, fiber.StatusBadRequest, "name, city et country sont obligatoires")
	}

	res, err := h.DB.Exec(`INSERT INTO venues (name, city, country) VALUES (?, ?, ?)`, v.Name, v.City, v.Country)
	if err != nil {
		return serverError(c, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return serverError(c, err)
	}
	v.ID = strconv.FormatInt(id, 10)
	return c.Status(fiber.StatusCreated).JSON(v)
}

func (h *Handler) DeleteVenue(c *fiber.Ctx) error {
	n, err := h.countConcerts("venue_id", c.Params("id"))
	if err != nil {
		return serverError(c, err)
	}
	if n > 0 {
		return jsonError(c, fiber.StatusConflict, "impossible : ce lieu a des concerts")
	}
	return h.deleteByID(c, "venues", "lieu")
}
