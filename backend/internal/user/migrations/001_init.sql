-- таблицы модуля user лежат в своей схеме
-- +goose Up
CREATE SCHEMA users;
-- LOCAL: схема по умолчанию только внутри этой миграции
SET LOCAL search_path TO users;

CREATE TABLE accounts (
    id            BIGSERIAL PRIMARY KEY,
    login         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    secret_code   TEXT        NOT NULL UNIQUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE profiles (
    id           BIGSERIAL PRIMARY KEY,
    account_id   BIGINT      NOT NULL UNIQUE REFERENCES accounts (id) ON DELETE CASCADE,
    display_name TEXT        NOT NULL,
    -- картинка аватара из platform/files; нет аватара — пусто.
    -- Старый аватар после замены удалит фоновая чистка (internal/cleanup)
    avatar_file_id BIGINT,
    bio          TEXT        NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    id           BIGSERIAL PRIMARY KEY,
    token        TEXT        NOT NULL UNIQUE,
    account_id   BIGINT      NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    profile_id   BIGINT      NOT NULL REFERENCES profiles (id) ON DELETE CASCADE,
    user_agent   TEXT        NOT NULL DEFAULT '',
    ip           TEXT        NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ NOT NULL
);

CREATE INDEX sessions_account_id_idx ON sessions (account_id);
