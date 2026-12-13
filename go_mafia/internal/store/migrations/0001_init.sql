-- Users: login/password accounts. No personal data is collected.
CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    username      TEXT        NOT NULL,
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_username_lower_idx ON users (lower(username));

-- Rooms: the authoritative room state is kept as a JSON snapshot (state),
-- written in one transaction together with members/games/history.
CREATE TABLE rooms (
    id         BIGSERIAL PRIMARY KEY,
    code       TEXT        NOT NULL,
    owner_id   BIGINT      NOT NULL REFERENCES users (id),
    owner_mode TEXT        NOT NULL CHECK (owner_mode IN ('player', 'host')),
    status     TEXT        NOT NULL CHECK (status IN ('lobby', 'playing', 'finished', 'closed')),
    settings   JSONB       NOT NULL,
    state      JSONB       NOT NULL,
    version    BIGINT      NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- A code identifies exactly one active room.
CREATE UNIQUE INDEX rooms_active_code_idx ON rooms (code) WHERE status IN ('lobby', 'playing');
CREATE INDEX rooms_status_idx ON rooms (status);

-- Members of ACTIVE rooms only (rows are removed when a room finishes).
-- A user can have at most one seat in at most one active room.
CREATE TABLE room_members (
    room_id   BIGINT      NOT NULL REFERENCES rooms (id) ON DELETE CASCADE,
    user_id   BIGINT      NOT NULL REFERENCES users (id),
    name      TEXT        NOT NULL,
    is_host   BOOLEAN     NOT NULL DEFAULT false,
    joined_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (room_id, user_id)
);
CREATE UNIQUE INDEX room_members_user_idx ON room_members (user_id);
CREATE UNIQUE INDEX room_members_name_idx ON room_members (room_id, lower(name));

CREATE TABLE games (
    id         BIGSERIAL PRIMARY KEY,
    room_id    BIGINT      NOT NULL REFERENCES rooms (id),
    status     TEXT        NOT NULL CHECK (status IN ('active', 'finished', 'aborted')),
    winner     TEXT,
    settings   JSONB       NOT NULL,
    rounds     INT         NOT NULL DEFAULT 0,
    started_at TIMESTAMPTZ NOT NULL,
    ended_at   TIMESTAMPTZ
);
CREATE INDEX games_room_idx ON games (room_id);

-- Personal history entry per participant of a finished/aborted game.
CREATE TABLE game_history (
    id               BIGSERIAL PRIMARY KEY,
    game_id          BIGINT      NOT NULL REFERENCES games (id),
    user_id          BIGINT      NOT NULL REFERENCES users (id),
    room_code        TEXT        NOT NULL,
    name             TEXT        NOT NULL,
    role             TEXT,
    result           TEXT        NOT NULL,
    winner           TEXT,
    status           TEXT        NOT NULL,
    rounds           INT         NOT NULL,
    started_at       TIMESTAMPTZ NOT NULL,
    ended_at         TIMESTAMPTZ NOT NULL,
    duration_seconds INT         NOT NULL,
    roster           JSONB       NOT NULL,
    UNIQUE (game_id, user_id)
);
CREATE INDEX game_history_user_idx ON game_history (user_id, ended_at DESC);
