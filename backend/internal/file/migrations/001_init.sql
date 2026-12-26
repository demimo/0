
-- +goose Up
CREATE SCHEMA files;

SET LOCAL search_path TO files;


CREATE TABLE files (
    id         BIGSERIAL PRIMARY KEY,
    key        TEXT        NOT NULL UNIQUE,
    name       TEXT        NOT NULL,
    type       TEXT        NOT NULL,
    size       BIGINT      NOT NULL,
    author_id  BIGINT      NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);


CREATE INDEX files_author_id_idx ON files (author_id);
