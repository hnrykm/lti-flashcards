// Package flashcards serves the deck and card API.
//
// Every query filters by the course in the user's session token, so one
// course can never see or change another's data. A deck or card in another
// course gets the same 404 as one that doesn't exist.
package flashcards

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hnrykm/lti-flashcards/internal/auth"
)

type Handler struct {
	DB *pgxpool.Pool
}

type Deck struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Card struct {
	ID    int64  `json:"id"`
	Front string `json:"front"`
	Back  string `json:"back"`
}

// Register adds the routes. The router must already run auth.Middleware.
// Anyone in the course can read; only instructors can make changes.
func (h *Handler) Register(r fiber.Router) {
	r.Get("/decks", h.listDecks)
	r.Post("/decks", auth.RequireInstructor, h.createDeck)
	r.Get("/decks/:id", h.getDeck)
	r.Put("/decks/:id", auth.RequireInstructor, h.updateDeck)
	r.Delete("/decks/:id", auth.RequireInstructor, h.deleteDeck)
	r.Post("/decks/:id/cards", auth.RequireInstructor, h.createCard)
	r.Put("/cards/:id", auth.RequireInstructor, h.updateCard)
	r.Delete("/cards/:id", auth.RequireInstructor, h.deleteCard)
}

// --- helpers ---

func courseID(c fiber.Ctx) int64 {
	return auth.FromCtx(c).CourseID
}

func pathID(c fiber.Ctx) (int64, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	return id, nil
}

// notFound turns "no rows" into a 404. Any other error becomes a 500.
func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fiber.ErrNotFound
	}
	return err
}

// checkText trims the value and checks its length in characters. The
// database has the same limits as a backup.
func checkText(field, value string, max int) (string, error) {
	value = strings.TrimSpace(value)
	n := utf8.RuneCountInString(value)
	if n == 0 {
		return "", fiber.NewError(fiber.StatusBadRequest, field+" is required")
	}
	if n > max {
		return "", fiber.NewError(fiber.StatusBadRequest, field+" is too long")
	}
	return value, nil
}

func readDeck(c fiber.Ctx) (Deck, error) {
	var d Deck
	if err := c.Bind().JSON(&d); err != nil {
		return d, fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	var err error
	d.Name, err = checkText("name", d.Name, 100)
	return d, err
}

func readCard(c fiber.Ctx) (Card, error) {
	var card Card
	if err := c.Bind().JSON(&card); err != nil {
		return card, fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}
	var err error
	if card.Front, err = checkText("front", card.Front, 1000); err != nil {
		return card, err
	}
	card.Back, err = checkText("back", card.Back, 1000)
	return card, err
}

// --- decks ---

func (h *Handler) listDecks(c fiber.Ctx) error {
	rows, err := h.DB.Query(c.Context(),
		`SELECT id, name FROM decks WHERE course_id = $1 ORDER BY id`, courseID(c))
	if err != nil {
		return err
	}
	decks, err := pgx.CollectRows(rows, pgx.RowToStructByName[Deck])
	if err != nil {
		return err
	}
	return c.JSON(decks)
}

// getDeck returns the deck with its cards.
func (h *Handler) getDeck(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var d Deck
	err = h.DB.QueryRow(c.Context(),
		`SELECT id, name FROM decks WHERE id = $1 AND course_id = $2`,
		id, courseID(c)).Scan(&d.ID, &d.Name)
	if err != nil {
		return notFound(err)
	}
	rows, err := h.DB.Query(c.Context(),
		`SELECT id, front, back FROM cards WHERE deck_id = $1 ORDER BY id`, id)
	if err != nil {
		return err
	}
	cards, err := pgx.CollectRows(rows, pgx.RowToStructByName[Card])
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"id": d.ID, "name": d.Name, "cards": cards})
}

func (h *Handler) createDeck(c fiber.Ctx) error {
	d, err := readDeck(c)
	if err != nil {
		return err
	}
	err = h.DB.QueryRow(c.Context(),
		`INSERT INTO decks (course_id, name) VALUES ($1, $2) RETURNING id`,
		courseID(c), d.Name).Scan(&d.ID)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(d)
}

func (h *Handler) updateDeck(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	d, err := readDeck(c)
	if err != nil {
		return err
	}
	err = h.DB.QueryRow(c.Context(),
		`UPDATE decks SET name = $3 WHERE id = $1 AND course_id = $2 RETURNING id`,
		id, courseID(c), d.Name).Scan(&d.ID)
	if err != nil {
		return notFound(err)
	}
	return c.JSON(d)
}

// deleteDeck also deletes the deck's cards (ON DELETE CASCADE in the schema).
func (h *Handler) deleteDeck(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	tag, err := h.DB.Exec(c.Context(),
		`DELETE FROM decks WHERE id = $1 AND course_id = $2`, id, courseID(c))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fiber.ErrNotFound
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// --- cards ---

// createCard only inserts if the deck is in this course: otherwise the SELECT
// finds no deck, nothing is inserted, and Scan reports no rows.
func (h *Handler) createCard(c fiber.Ctx) error {
	deckID, err := pathID(c)
	if err != nil {
		return err
	}
	card, err := readCard(c)
	if err != nil {
		return err
	}
	err = h.DB.QueryRow(c.Context(),
		`INSERT INTO cards (deck_id, front, back)
		 SELECT id, $3, $4 FROM decks WHERE id = $1 AND course_id = $2
		 RETURNING id`,
		deckID, courseID(c), card.Front, card.Back).Scan(&card.ID)
	if err != nil {
		return notFound(err)
	}
	return c.Status(fiber.StatusCreated).JSON(card)
}

func (h *Handler) updateCard(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	card, err := readCard(c)
	if err != nil {
		return err
	}
	err = h.DB.QueryRow(c.Context(),
		`UPDATE cards SET front = $3, back = $4
		 FROM decks
		 WHERE cards.id = $1 AND cards.deck_id = decks.id AND decks.course_id = $2
		 RETURNING cards.id`,
		id, courseID(c), card.Front, card.Back).Scan(&card.ID)
	if err != nil {
		return notFound(err)
	}
	return c.JSON(card)
}

func (h *Handler) deleteCard(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	tag, err := h.DB.Exec(c.Context(),
		`DELETE FROM cards USING decks
		 WHERE cards.id = $1 AND cards.deck_id = decks.id AND decks.course_id = $2`,
		id, courseID(c))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fiber.ErrNotFound
	}
	return c.SendStatus(fiber.StatusNoContent)
}
