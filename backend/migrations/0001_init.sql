CREATE TABLE users (
    id              TEXT PRIMARY KEY,
    token           TEXT UNIQUE NOT NULL,
    expo_push_token TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
