// Package auth issues and checks the app's own session tokens.
//
// After an LTI launch is checked, the app issues its own short-lived JWT.
// Angular sends it as "Authorization: Bearer <token>" on every API call.
package auth

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jws"
)

// Session is what the app knows about the user. It is the token's payload.
type Session struct {
	CourseID   int64  `json:"course_id"`
	UserID     string `json:"sub"`
	Name       string `json:"name"`
	Instructor bool   `json:"instructor"`
	ExpiresAt  int64  `json:"exp"`
}

// Signer signs and checks tokens with one shared secret.
type Signer struct {
	secret []byte
}

func NewSigner(secret string) (*Signer, error) {
	if len(secret) < 32 {
		return nil, errors.New("SESSION_SECRET must be at least 32 characters")
	}
	return &Signer{secret: []byte(secret)}, nil
}

// Issue returns a signed token that is valid for one hour.
func (s *Signer) Issue(sess Session) (string, error) {
	sess.ExpiresAt = time.Now().Add(time.Hour).Unix()
	payload, err := json.Marshal(sess)
	if err != nil {
		return "", err
	}
	token, err := jws.Sign(payload, jws.WithKey(jwa.HS256(), s.secret))
	return string(token), err
}

// Middleware rejects requests without a valid token and stores the session
// for handlers to read with FromCtx.
func (s *Signer) Middleware(c fiber.Ctx) error {
	invalid := fiber.NewError(fiber.StatusUnauthorized, "invalid or expired session token")
	token, _ := strings.CutPrefix(c.Get("Authorization"), "Bearer ")
	// Only HS256 with our secret is accepted, so a token can't pick another algorithm.
	payload, err := jws.Verify([]byte(token), jws.WithKey(jwa.HS256(), s.secret))
	if err != nil {
		return invalid
	}
	var sess Session
	if json.Unmarshal(payload, &sess) != nil || sess.CourseID <= 0 || time.Now().Unix() >= sess.ExpiresAt {
		return invalid
	}
	c.Locals("session", sess)
	return c.Next()
}

// RequireInstructor rejects students. Use it after Middleware.
func RequireInstructor(c fiber.Ctx) error {
	if !FromCtx(c).Instructor {
		return fiber.NewError(fiber.StatusForbidden, "instructors only")
	}
	return c.Next()
}

// FromCtx returns the session that Middleware stored.
func FromCtx(c fiber.Ctx) Session {
	sess, _ := c.Locals("session").(Session)
	return sess
}
