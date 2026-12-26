-- +goose Up
CREATE SCHEMA notes;

SET LOCAL search_path TO notes;

CREATE TABLE counters (
    profile_id BIGINT PRIMARY KEY,
    last_number BIGINT NOT NULL
);

CREATE TABLE notes (
    id BIGSERIAL PRIMARY KEY,
    profile_id BIGINT NOT NULL REFERENCES counters (profile_id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX notes_profile_id_idx ON notes (profile_id, id DESC);
