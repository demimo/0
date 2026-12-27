-- +goose Up
CREATE TABLE files.uploads (
    id text PRIMARY KEY,
    author_id bigint NOT NULL,
    name text NOT NULL,
    type text NOT NULL,
    size bigint NOT NULL CHECK (size >= 0),
    expires_at timestamptz NOT NULL,
    consumed boolean NOT NULL DEFAULT false
);
CREATE INDEX uploads_expiry_idx ON files.uploads (expires_at);
CREATE INDEX uploads_author_idx ON files.uploads (author_id) WHERE NOT consumed;

-- Ключи, для которых запись в S3 могла пережить откат SQL.
CREATE TABLE files.retired_objects (
    key text PRIMARY KEY,
    retired_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX retired_objects_time_idx ON files.retired_objects (retired_at);
