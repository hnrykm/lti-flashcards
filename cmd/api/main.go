package main

import (
	"context"
	"errors"
	"log"
	"os"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hnrykm/lti-flashcards/internal/auth"
	"github.com/hnrykm/lti-flashcards/internal/flashcards"
	"github.com/hnrykm/lti-flashcards/internal/lti"
)

func main() {
	signer, err := auth.NewSigner(os.Getenv("SESSION_SECRET"))
	if err != nil {
		log.Fatal(err)
	}

	db, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(context.Background()); err != nil {
		log.Fatal("can't reach the database: ", err)
	}

	app := fiber.New(fiber.Config{ErrorHandler: jsonErrors})
	app.Use(recover.New()) // a panic becomes a 500 instead of a crash

	// The LMS and the user's browser call these during a launch.
	(&lti.Handler{DB: db, Signer: signer}).Register(app)

	// Every API route needs the session token from a launch.
	api := app.Group("/api", signer.Middleware)
	(&flashcards.Handler{DB: db}).Register(api)

	// Serve the Angular build when there is one (the Docker image has it).
	// Unknown paths get index.html so Angular's router can handle them.
	if dir := os.Getenv("PUBLIC_DIR"); dir != "" {
		app.Get("/*", static.New(dir, static.Config{
			NotFoundHandler: func(c fiber.Ctx) error {
				if strings.HasPrefix(c.Path(), "/api/") || strings.HasPrefix(c.Path(), "/lti/") {
					return fiber.ErrNotFound
				}
				return c.Status(fiber.StatusOK).SendFile(dir + "/index.html")
			},
		}))
	}

	log.Fatal(app.Listen(":3000"))
}

// jsonErrors sends every error as JSON: {"error": "..."}. A *fiber.Error is an
// expected problem, so the user sees its message. Anything else is logged and
// the user only sees "internal server error".
func jsonErrors(c fiber.Ctx, err error) error {
	code, msg := fiber.StatusInternalServerError, "internal server error"
	var fe *fiber.Error
	if errors.As(err, &fe) {
		code, msg = fe.Code, fe.Message
	} else {
		log.Printf("error: %s %s: %v", c.Method(), c.Path(), err)
	}
	return c.Status(code).JSON(fiber.Map{"error": msg})
}
