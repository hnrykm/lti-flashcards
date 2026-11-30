# LTI Flashcards

[![CI](https://github.com/hnrykm/lti-flashcards/actions/workflows/ci.yml/badge.svg)](https://github.com/hnrykm/lti-flashcards/actions/workflows/ci.yml)

An LTI 1.3 tool that a course launches into. Instructors create decks and flashcards for their
course; students study them. It's kept small on purpose, as a project for learning Go and Angular.

- **API:** Go 1.27, Fiber v3, PostgreSQL 16 (pgx v5), lestrrat-go/jwx v3
- **UI:** Angular 22 (standalone components, signals) and Bootstrap 5.3
- **Packaging:** one Docker image holds the Go API and the built Angular files; `docker compose`
  adds Postgres and a local Moodle to launch from

## Run it

```sh
echo "127.0.0.1 moodle" | sudo tee -a /etc/hosts   # once; see "Why moodle:8080" below
docker compose up -d --build
./scripts/moodle-setup.sh                          # registers the tool in Moodle
```

Then log in to **http://moodle:8080** as `admin` / `Admin123!` (instructor) or `student` /
`Student123!` and open the **Flashcards** activity in *Biology 101*. The setup script prints the
direct link. Moodle's first start takes about a minute.

The schema in `db/migrations/` only runs on a fresh database. After changing it, run
`docker compose down -v` (this deletes all data) and start again.

### Local development only

These defaults are in the repo so the stack starts with one command. They are public, so never
use them anywhere real:

| What | Default |
|---|---|
| `SESSION_SECRET` | `dev-only-session-secret-change-me-0123456789` |
| App database login | `flashcards` / `flashcards` |
| Moodle database login | `moodle` / `moodle` |
| Moodle accounts | `admin` / `Admin123!`, `student` / `Student123!` |

Anywhere real, set your own `SESSION_SECRET` (at least 32 characters, for example
`openssl rand -hex 32`) and `DATABASE_URL`.

### Without Docker

```sh
docker compose up -d db
export DATABASE_URL=postgres://flashcards:flashcards@localhost:5432/flashcards
export SESSION_SECRET=$(openssl rand -hex 32)
go run ./cmd/api                     # API on :3000
cd web && npm install && npm start   # Angular on :4200, proxies /api and /lti to :3000
```

Angular 22 needs Node 22.22.3+ or 24.15+.

### Checks

```sh
go build ./... && go vet ./...
cd web && npx ng build
```

CI (`.github/workflows/ci.yml`) runs the same checks on every push and pull request to `main`.

## How a launch works

```mermaid
sequenceDiagram
    participant B as Browser
    participant L as LMS (Moodle)
    participant T as Tool (Go)
    participant DB as Postgres

    B->>L: Open the Flashcards activity
    L->>B: Auto-submit form
    B->>T: POST /lti/login (iss, login_hint, lti_message_hint)
    T->>DB: Save random state + nonce (10 min)
    T->>B: Redirect to LMS auth URL (state, nonce, client_id, redirect_uri)
    B->>L: GET /mod/lti/auth.php
    L->>B: Auto-submit form with a signed id_token
    B->>T: POST /lti/launch (id_token, state)
    T->>DB: Load state → nonce, platform
    T->>L: GET the LMS's public keys (JWKS)
    T->>T: Verify signature, check iss, aud/azp, exp, iat, nonce,<br/>deployment_id, message_type, version
    T->>DB: Mark nonce used; find or create the course
    T->>B: Redirect to /#token=<1-hour session JWT>
    B->>T: Angular calls /api/* with Authorization: Bearer
```

## Endpoints

| Method | Path | Who | Success | Errors |
|---|---|---|---|---|
| GET, POST | `/lti/login` | Platform | Redirect to platform | 400 unknown issuer |
| POST | `/lti/launch` | Platform | Redirect to `/#token=...` | 401 invalid token or state |
| GET | `/api/decks` | Course members | 200 decks for the course | 401 |
| POST | `/api/decks` | Instructors | 201 deck | 400, 401, 403 |
| GET | `/api/decks/:id` | Course members | 200 deck with its cards | 401, 404 |
| PUT | `/api/decks/:id` | Instructors | 200 deck | 400, 401, 403, 404 |
| DELETE | `/api/decks/:id` | Instructors | 204 | 401, 403, 404 |
| POST | `/api/decks/:id/cards` | Instructors | 201 card | 400, 401, 403, 404 |
| PUT | `/api/cards/:id` | Instructors | 200 card | 400, 401, 403, 404 |
| DELETE | `/api/cards/:id` | Instructors | 204 | 401, 403, 404 |

Every error is JSON: `{"error": "..."}`.

## Design decisions

- **Validate every claim.** A valid signature only proves the LMS signed *some* token. `aud` stops
  a token meant for another tool from being replayed here, `nonce` plus the `used` flag stops replays
  of this one, and `deployment_id` stops another deployment on the same LMS from reaching our data.
  The checks are in `internal/lti/claims.go`.
- **Scope every query by course.** The course ID comes only from the signed session token, never the
  request. A deck or card in another course returns 404, not 403, so IDs don't leak.
- **Role from the launch.** Instructor, content developer, admin and TA roles can edit; everyone
  else reads. The API enforces it with middleware; the UI just hides the buttons.
- **Own session token after the launch.** The LMS's id_token is checked once; after that the tool
  issues a 1-hour HS256 JWT so API calls don't depend on the LMS.
- **One container.** Fiber serves the Angular build, so there's one image, one origin and no CORS.

## Shortcuts, and what I'd add next

- **Token in the URL fragment.** Simple, and fragments never reach server logs. In production I'd
  redirect with a one-time code and exchange it for the token, because URLs end up in browser history.
- **Keys fetched on every launch.** The tool downloads the LMS's public keys each time instead of
  caching them. Launches are rare, so this is fine here; a busy tool would cache them.
- **One platform row instead of Dynamic Registration.** `scripts/moodle-setup.sh` stands in for
  LTI Dynamic Registration, which would let an admin install the tool from a URL.
- **No tests, API docs or migration tool,** to keep the code small.

## Why moodle:8080

The browser and the app container must both reach Moodle at the address Moodle calls itself (its
`wwwroot`, which is also the token issuer). Moodle redirects any other host name, so `localhost:8080`
fails from inside the app container. `moodle` resolves to Moodle on the Docker network and, with the
hosts entry, to 127.0.0.1 in your browser.

## Layout

```
cmd/api/main.go                    starts the server, connects the parts, serves the Angular build
internal/auth/auth.go              session token and the middleware that checks it
internal/lti/                      login.go, launch.go, claims.go (the launch checks)
internal/flashcards/flashcards.go  deck and card routes with their SQL
db/migrations/001_init.sql         schema (run by Postgres on first start)
scripts/moodle-setup.*             registers the tool in the local Moodle
web/src/main.ts                    starts Angular: routes, HTTP client
web/src/app/                       one file per screen, plus session.ts and api.ts
```

## License

MIT. See [LICENSE](LICENSE).
