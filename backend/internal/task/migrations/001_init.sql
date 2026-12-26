
-- +goose Up
CREATE SCHEMA tasks;

SET LOCAL search_path TO tasks;






CREATE TABLE company_tasks (
    id             BIGSERIAL PRIMARY KEY,
    company_id     BIGINT      NOT NULL,
    author_id      BIGINT      NOT NULL,
    responsible_id BIGINT      NOT NULL,
    title          TEXT        NOT NULL,
    description    TEXT        NOT NULL DEFAULT '',

    status         TEXT        NOT NULL DEFAULT 'new',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX company_tasks_company_id_idx ON company_tasks (company_id);
CREATE INDEX company_tasks_responsible_id_idx ON company_tasks (responsible_id);


CREATE TABLE personal_tasks (
    id          BIGSERIAL PRIMARY KEY,
    author_id   BIGINT      NOT NULL,
    title       TEXT        NOT NULL,
    description TEXT        NOT NULL DEFAULT '',
    status      TEXT        NOT NULL DEFAULT 'new',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX personal_tasks_author_id_idx ON personal_tasks (author_id);
