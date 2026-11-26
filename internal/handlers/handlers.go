// Package handlers contient les handlers HTTP, un fichier par ressource.
package handlers

import (
	"database/sql"
	"log"

	"github.com/gofiber/fiber/v2"
)

// Handler regroupe les dépendances partagées par tous les handlers.
type Handler struct {
	DB *sql.DB
}

func New(db *sql.DB) *Handler {
	return &Handler{DB: db}
}

func jsonError(c *fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(fiber.Map{"error": msg})
}

func serverError(c *fiber.Ctx, err error) error {
	log.Println("erreur :", err)
	return jsonError(c, fiber.StatusInternalServerError, "erreur serveur")
}

// exists vérifie qu'une ligne existe. table vient toujours d'une constante
// du code, jamais de l'utilisateur.
func (h *Handler) exists(table, id string) (bool, error) {
	var ok bool
	err := h.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM `+table+` WHERE id = ?)`, id).Scan(&ok)
	return ok, err
}

// countConcerts compte les concerts liés à un artiste ou à un lieu.
// column vaut "artist_id" ou "venue_id" (constantes uniquement).
func (h *Handler) countConcerts(column, id string) (int, error) {
	var n int
	err := h.DB.QueryRow(`SELECT COUNT(*) FROM concerts WHERE `+column+` = ?`, id).Scan(&n)
	return n, err
}

// deleteByID supprime une ligne par id et répond 204, ou 404 si elle n'existe pas.
func (h *Handler) deleteByID(c *fiber.Ctx, table, label string) error {
	res, err := h.DB.Exec(`DELETE FROM `+table+` WHERE id = ?`, c.Params("id"))
	if err != nil {
		return serverError(c, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return serverError(c, err)
	}
	if n == 0 {
		return jsonError(c, fiber.StatusNotFound, label+" introuvable")
	}
	return c.SendStatus(fiber.StatusNoContent)
}
