package lti

import (
	"crypto/rand"
	"errors"
	"net/url"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hnrykm/lti-flashcards/internal/auth"
)

// Handler serves the two LTI endpoints.
type Handler struct {
	DB     *pgxpool.Pool
	Signer *auth.Signer
}

func (h *Handler) Register(app *fiber.App) {
	app.Get("/lti/login", h.login)
	app.Post("/lti/login", h.login)
	app.Post("/lti/launch", h.launch)
}

// platform is one registered LMS (one row in the platforms table).
type platform struct {
	ID           int64
	Issuer       string
	ClientID     string
	DeploymentID string
	AuthLoginURL string
	JWKSURL      string
}

const platformColumns = `id, issuer, client_id, deployment_id, auth_login_url, jwks_url`

func scanPlatform(row pgx.Row) (platform, error) {
	var p platform
	err := row.Scan(&p.ID, &p.Issuer, &p.ClientID, &p.DeploymentID, &p.AuthLoginURL, &p.JWKSURL)
	return p, err
}

// param reads a value from the query string (GET) or the form body (POST).
func param(c fiber.Ctx, name string) string {
	if v := c.Query(name); v != "" {
		return v
	}
	return c.FormValue(name)
}

// login is step 1 of the launch. The LMS sends iss and login_hint; we save a
// fresh state and nonce, then send the browser to the LMS to ask for a signed
// id_token, which the LMS posts to /lti/launch.
func (h *Handler) login(c fiber.Ctx) error {
	iss, loginHint := param(c, "iss"), param(c, "login_hint")
	if iss == "" || loginHint == "" {
		return fiber.NewError(fiber.StatusBadRequest, "iss and login_hint are required")
	}

	// client_id is optional in the login request, so only match it when sent.
	p, err := scanPlatform(h.DB.QueryRow(c.Context(),
		`SELECT `+platformColumns+` FROM platforms
		 WHERE issuer = $1 AND ($2 = '' OR client_id = $2) ORDER BY id LIMIT 1`,
		iss, param(c, "client_id")))
	if errors.Is(err, pgx.ErrNoRows) {
		return fiber.NewError(fiber.StatusBadRequest, "unknown issuer")
	}
	if err != nil {
		return err
	}

	state, nonce := rand.Text(), rand.Text()
	_, err = h.DB.Exec(c.Context(),
		`INSERT INTO oidc_states (state, nonce, platform_id, expires_at) VALUES ($1, $2, $3, $4)`,
		state, nonce, p.ID, time.Now().Add(10*time.Minute))
	if err != nil {
		return err
	}

	q := url.Values{
		"scope":         {"openid"},
		"response_type": {"id_token"},
		"response_mode": {"form_post"},
		"prompt":        {"none"},
		"client_id":     {p.ClientID},
		"redirect_uri":  {c.BaseURL() + "/lti/launch"},
		"login_hint":    {loginHint},
		"state":         {state},
		"nonce":         {nonce},
	}
	if hint := param(c, "lti_message_hint"); hint != "" {
		q.Set("lti_message_hint", hint)
	}
	return c.Redirect().To(p.AuthLoginURL + "?" + q.Encode())
}
