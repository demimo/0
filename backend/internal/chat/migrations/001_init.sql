-- таблицы модуля chat лежат в своей схеме
-- +goose Up
CREATE SCHEMA chats;
-- LOCAL: схема по умолчанию только внутри этой миграции
SET LOCAL search_path TO chats;

-- Модуль не ссылается на таблицы других модулей: company_id, task_id, author_id
-- и file_id — просто числа. Сообщения удалённых задач и компаний удаляет
-- фоновая чистка (internal/cleanup).
-- file_id — прикреплённый файл из platform/files; у сообщения без файла — пусто.
-- Имя, тип и размер файла копируются в сообщение при отправке: файл не меняется,
-- поэтому за ними не нужно ходить в чужую схему.

-- сообщения в задаче компании
CREATE TABLE company_task_messages (
    id         BIGSERIAL PRIMARY KEY,
    task_id    BIGINT      NOT NULL,
    author_id  BIGINT      NOT NULL, -- профиль автора
    text       TEXT        NOT NULL,
    file_id    BIGINT,
    file_name  TEXT        NOT NULL DEFAULT '',
    file_type  TEXT        NOT NULL DEFAULT '',
    file_size  BIGINT      NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX company_task_messages_task_id_idx ON company_task_messages (task_id, id);

-- сообщения в личной задаче
CREATE TABLE personal_task_messages (
    id         BIGSERIAL PRIMARY KEY,
    task_id    BIGINT      NOT NULL,
    author_id  BIGINT      NOT NULL, -- профиль автора
    text       TEXT        NOT NULL,
    file_id    BIGINT,
    file_name  TEXT        NOT NULL DEFAULT '',
    file_type  TEXT        NOT NULL DEFAULT '',
    file_size  BIGINT      NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX personal_task_messages_task_id_idx ON personal_task_messages (task_id, id);

-- сообщения в общем чате компании
CREATE TABLE company_messages (
    id         BIGSERIAL PRIMARY KEY,
    company_id BIGINT      NOT NULL,
    author_id  BIGINT      NOT NULL, -- профиль автора
    text       TEXT        NOT NULL,
    file_id    BIGINT,
    file_name  TEXT        NOT NULL DEFAULT '',
    file_type  TEXT        NOT NULL DEFAULT '',
    file_size  BIGINT      NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX company_messages_company_id_idx ON company_messages (company_id, id);

-- личные сообщения между двумя пользователями: author_id пишет recipient_id.
-- Переписка двух людей — все сообщения между ними в обе стороны.
-- Когда оба удалили аккаунт, переписку удаляет фоновая чистка
CREATE TABLE direct_messages (
    id           BIGSERIAL PRIMARY KEY,
    author_id    BIGINT      NOT NULL, -- профиль автора
    recipient_id BIGINT      NOT NULL, -- профиль получателя
    text         TEXT        NOT NULL,
    file_id      BIGINT,
    file_name    TEXT        NOT NULL DEFAULT '',
    file_type    TEXT        NOT NULL DEFAULT '',
    file_size    BIGINT      NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX direct_messages_author_idx ON direct_messages (author_id, recipient_id, id);
CREATE INDEX direct_messages_recipient_idx ON direct_messages (recipient_id, author_id, id);

-- поиск по тексту сообщений: ILIKE '%слово%' по триграммам — находит и часть слова,
-- а индекс не даёт перебирать все сообщения подряд
CREATE EXTENSION pg_trgm;
CREATE INDEX company_task_messages_text_idx ON company_task_messages USING gin (text gin_trgm_ops);
CREATE INDEX personal_task_messages_text_idx ON personal_task_messages USING gin (text gin_trgm_ops);
CREATE INDEX company_messages_text_idx ON company_messages USING gin (text gin_trgm_ops);
CREATE INDEX direct_messages_text_idx ON direct_messages USING gin (text gin_trgm_ops);
