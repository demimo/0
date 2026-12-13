-- таблицы модуля company лежат в своей схеме
-- +goose Up
CREATE SCHEMA companies;
-- LOCAL: схема по умолчанию только внутри этой миграции
SET LOCAL search_path TO companies;

CREATE TABLE companies (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT        NOT NULL,
    join_code  TEXT        NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- profile_id — id публичного профиля из модуля user;
-- внешнего ключа нет: модули не ссылаются на таблицы друг друга
CREATE TABLE members (
    id         BIGSERIAL PRIMARY KEY,
    company_id BIGINT      NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
    profile_id BIGINT      NOT NULL,
    -- owner — владелец, admin — админ, member — участник
    role       TEXT        NOT NULL DEFAULT 'member' CHECK (role IN ('owner', 'admin', 'member')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    
    UNIQUE (company_id, profile_id)
);

CREATE INDEX members_profile_id_idx ON members (profile_id);
