-- A registered LMS. scripts/moodle-setup.sh adds the local Moodle.
CREATE TABLE platforms (
  id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  issuer         TEXT NOT NULL,
  client_id      TEXT NOT NULL,
  deployment_id  TEXT NOT NULL,
  auth_login_url TEXT NOT NULL,
  jwks_url       TEXT NOT NULL,
  UNIQUE (issuer, client_id)
);

-- Saved by /lti/login and checked by /lti/launch.
CREATE TABLE oidc_states (
  state          TEXT PRIMARY KEY,
  nonce          TEXT NOT NULL UNIQUE,
  platform_id    BIGINT NOT NULL REFERENCES platforms(id),
  used           BOOLEAN NOT NULL DEFAULT false,
  expires_at     TIMESTAMPTZ NOT NULL
);

-- One row per LMS course that has launched the tool.
CREATE TABLE courses (
  id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  platform_id    BIGINT NOT NULL REFERENCES platforms(id),
  context_id     TEXT NOT NULL,
  UNIQUE (platform_id, context_id)
);

CREATE TABLE decks (
  id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  course_id      BIGINT NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  name           TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100)
);

CREATE TABLE cards (
  id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  deck_id        BIGINT NOT NULL REFERENCES decks(id) ON DELETE CASCADE,
  front          TEXT NOT NULL CHECK (char_length(front) BETWEEN 1 AND 1000),
  back           TEXT NOT NULL CHECK (char_length(back) BETWEEN 1 AND 1000)
);
