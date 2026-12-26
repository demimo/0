
-- +goose Up
CREATE SCHEMA companies;

SET LOCAL search_path TO companies;

CREATE TABLE companies (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT        NOT NULL,
    join_code  TEXT        NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);



CREATE TABLE members (
    id         BIGSERIAL PRIMARY KEY,
    company_id BIGINT      NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
    profile_id BIGINT      NOT NULL,

    role       TEXT        NOT NULL DEFAULT 'member' CHECK (role IN ('owner', 'admin', 'member')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    UNIQUE (company_id, profile_id)
);

CREATE INDEX members_profile_id_idx ON members (profile_id);
