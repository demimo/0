-- таблицы модуля file лежат в своей схеме
-- +goose Up
CREATE SCHEMA files;
-- LOCAL: схема по умолчанию только внутри этой миграции
SET LOCAL search_path TO files;

-- загруженные файлы; сами байты — в S3-хранилище, здесь — где они лежат и что это
CREATE TABLE files (
    id         BIGSERIAL PRIMARY KEY,
    key        TEXT        NOT NULL UNIQUE, -- имя файла в хранилище
    name       TEXT        NOT NULL,        -- исходное имя, например "отчёт.pdf"
    type       TEXT        NOT NULL,        -- например "image/png"
    size       BIGINT      NOT NULL,        -- размер в байтах
    author_id  BIGINT      NOT NULL,        -- профиль того, кто загрузил
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- по нему считается, сколько места занял пользователь
CREATE INDEX files_author_id_idx ON files (author_id);
