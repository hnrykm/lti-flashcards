package lti

import (
	"encoding/json"
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jws"

	"github.com/hnrykm/lti-flashcards/internal/auth"
)

func unauthorized(msg string) error {
	return fiber.NewError(fiber.StatusUnauthorized, msg)
}

// launch is the end of the flow. The LMS form-posts id_token and state here.
// We check the state, verify the signature, check every claim, use up the
// nonce, and hand Angular our own session token.
func (h *Handler) launch(c fiber.Ctx) error {
	ctx := c.Context()
	idToken, state := c.FormValue("id_token"), c.FormValue("state")
	if idToken == "" || state == "" {
		return unauthorized("id_token and state are required")
	}

	// 1. The state must be one we saved at login, and not expired.
	var nonce string
	var used bool
	var platformID int64
	err := h.DB.QueryRow(ctx,
		`SELECT nonce, used, platform_id FROM oidc_states WHERE state = $1 AND expires_at > now()`,
		state).Scan(&nonce, &used, &platformID)
	if errors.Is(err, pgx.ErrNoRows) {
		return unauthorized("unknown or expired state")
	}
	if err != nil {
		return err
	}
	p, err := scanPlatform(h.DB.QueryRow(ctx,
		`SELECT `+platformColumns+` FROM platforms WHERE id = $1`, platformID))
	if err != nil {
		return err
	}

	// 2. The signature must match one of the LMS's published keys. WithKeySet
	// requires the token's kid and alg to match a key, so a token can't choose
	// its own key or algorithm (like "none").
	keys, err := jwk.Fetch(ctx, p.JWKSURL)
	if err != nil {
		return err
	}
	payload, err := jws.Verify([]byte(idToken), jws.WithKeySet(keys))
	if err != nil {
		log.Printf("lti launch: signature: %v", err)
		return unauthorized("id_token signature is invalid")
	}

	// 3. Every claim must match what we registered and what we sent at login.
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return unauthorized("id_token payload is not valid JSON claims")
	}
	if err := claims.Validate(p, nonce, used); err != nil {
		log.Printf("lti launch: %v", err)
		return unauthorized(err.Error())
	}

	// 4. Use the nonce up. "AND NOT used" means only one request can succeed,
	// even if the same id_token is posted twice at the same moment.
	tag, err := h.DB.Exec(ctx, `UPDATE oidc_states SET used = true WHERE state = $1 AND NOT used`, state)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return unauthorized("nonce was already used")
	}

	// 5. Find or create our course for this LMS course, then issue a session.
	// The do-nothing update makes RETURNING give the id when the row exists.
	var courseID int64
	err = h.DB.QueryRow(ctx,
		`INSERT INTO courses (platform_id, context_id) VALUES ($1, $2)
		 ON CONFLICT (platform_id, context_id) DO UPDATE SET context_id = EXCLUDED.context_id
		 RETURNING id`,
		p.ID, claims.Context.ID).Scan(&courseID)
	if err != nil {
		return err
	}
	token, err := h.Signer.Issue(auth.Session{
		CourseID:   courseID,
		UserID:     claims.Subject,
		Name:       claims.Name,
		Instructor: claims.IsInstructor(),
	})
	if err != nil {
		return err
	}

	// The part after # never reaches the server or its logs.
	return c.Redirect().To("/#token=" + token)
}
