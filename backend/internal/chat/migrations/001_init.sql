
-- +goose Up
CREATE SCHEMA chats;

SET LOCAL search_path TO chats;









CREATE TABLE company_task_messages (
    id         BIGSERIAL PRIMARY KEY,
    task_id    BIGINT      NOT NULL,
    author_id  BIGINT      NOT NULL,
    text       TEXT        NOT NULL,
    file_id    BIGINT,
    file_name  TEXT        NOT NULL DEFAULT '',
    file_type  TEXT        NOT NULL DEFAULT '',
    file_size  BIGINT      NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX company_task_messages_task_id_idx ON company_task_messages (task_id, id);


CREATE TABLE personal_task_messages (
    id         BIGSERIAL PRIMARY KEY,
    task_id    BIGINT      NOT NULL,
    author_id  BIGINT      NOT NULL,
    text       TEXT        NOT NULL,
    file_id    BIGINT,
    file_name  TEXT        NOT NULL DEFAULT '',
    file_type  TEXT        NOT NULL DEFAULT '',
    file_size  BIGINT      NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX personal_task_messages_task_id_idx ON personal_task_messages (task_id, id);


CREATE TABLE company_messages (
    id         BIGSERIAL PRIMARY KEY,
    company_id BIGINT      NOT NULL,
    author_id  BIGINT      NOT NULL,
    text       TEXT        NOT NULL,
    file_id    BIGINT,
    file_name  TEXT        NOT NULL DEFAULT '',
    file_type  TEXT        NOT NULL DEFAULT '',
    file_size  BIGINT      NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX company_messages_company_id_idx ON company_messages (company_id, id);




CREATE TABLE direct_messages (
    id           BIGSERIAL PRIMARY KEY,
    author_id    BIGINT      NOT NULL,
    recipient_id BIGINT      NOT NULL,
    text         TEXT        NOT NULL,
    file_id      BIGINT,
    file_name    TEXT        NOT NULL DEFAULT '',
    file_type    TEXT        NOT NULL DEFAULT '',
    file_size    BIGINT      NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX direct_messages_author_idx ON direct_messages (author_id, recipient_id, id);
CREATE INDEX direct_messages_recipient_idx ON direct_messages (recipient_id, author_id, id);
