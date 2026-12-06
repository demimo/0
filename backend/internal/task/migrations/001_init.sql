-- таблицы модуля task лежат в своей схеме
-- +goose Up
CREATE SCHEMA tasks;
-- LOCAL: схема по умолчанию только внутри этой миграции
SET LOCAL search_path TO tasks;

-- задачи компании.
-- company_id, author_id и responsible_id — id из других модулей, без внешних ключей:
-- модули не ссылаются на таблицы друг друга. Задачи удалённой компании удаляет
-- фоновая чистка (internal/cleanup). Задача остаётся в компании, даже если
-- её автор удалил аккаунт.
CREATE TABLE company_tasks (
    id             BIGSERIAL PRIMARY KEY,
    company_id     BIGINT      NOT NULL,
    author_id      BIGINT      NOT NULL,
    responsible_id BIGINT      NOT NULL,
    title          TEXT        NOT NULL,
    description    TEXT        NOT NULL DEFAULT '',
    -- статус — обычная строка без ограничения в базе: набор статусов задаёт сервис
    status         TEXT        NOT NULL DEFAULT 'new',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX company_tasks_company_id_idx ON company_tasks (company_id);
CREATE INDEX company_tasks_responsible_id_idx ON company_tasks (responsible_id);

-- личные задачи; author_id — id профиля из модуля user
CREATE TABLE personal_tasks (
    id          BIGSERIAL PRIMARY KEY,
    author_id   BIGINT      NOT NULL,
    title       TEXT        NOT NULL,
    description TEXT        NOT NULL DEFAULT '',
    status      TEXT        NOT NULL DEFAULT 'new',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX personal_tasks_author_id_idx ON personal_tasks (author_id);
