-- +goose Up
-- Не отмечаем базу как готовую, пока тексты заметок хранятся в PostgreSQL.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'notes' AND table_name = 'notes' AND column_name = 'content'
    ) THEN
        RAISE EXCEPTION 'Сначала завершите перенос заметок в S3 в предыдущей версии приложения';
    END IF;
END;
$$;
-- +goose StatementEnd

CREATE SCHEMA IF NOT EXISTS users;
CREATE SCHEMA IF NOT EXISTS companies;
CREATE SCHEMA IF NOT EXISTS tasks;
CREATE SCHEMA IF NOT EXISTS files;
CREATE SCHEMA IF NOT EXISTS notes;
CREATE SCHEMA IF NOT EXISTS chats;

CREATE TABLE IF NOT EXISTS users.accounts (
    id            BIGSERIAL PRIMARY KEY,
    login         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    secret_code   TEXT        NOT NULL UNIQUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS users.profiles (
    id             BIGSERIAL PRIMARY KEY,
    account_id     BIGINT      NOT NULL UNIQUE REFERENCES users.accounts (id) ON DELETE CASCADE,
    display_name   TEXT        NOT NULL,
    avatar_file_id BIGINT,
    bio            TEXT        NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS profiles_avatar_idx ON users.profiles (avatar_file_id)
    WHERE avatar_file_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS users.sessions (
    id         BIGSERIAL PRIMARY KEY,
    token      TEXT        NOT NULL UNIQUE,
    account_id BIGINT      NOT NULL REFERENCES users.accounts (id) ON DELETE CASCADE,
    profile_id BIGINT      NOT NULL REFERENCES users.profiles (id) ON DELETE CASCADE,
    user_agent TEXT        NOT NULL DEFAULT '',
    ip         TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS sessions_account_id_idx ON users.sessions (account_id);

CREATE TABLE IF NOT EXISTS companies.companies (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT        NOT NULL,
    join_code  TEXT        NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS companies.members (
    id         BIGSERIAL PRIMARY KEY,
    company_id BIGINT      NOT NULL REFERENCES companies.companies (id) ON DELETE CASCADE,
    profile_id BIGINT      NOT NULL,
    role       TEXT        NOT NULL DEFAULT 'member' CHECK (role IN ('owner', 'admin', 'member')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, profile_id)
);

CREATE INDEX IF NOT EXISTS members_profile_id_idx ON companies.members (profile_id);

CREATE TABLE IF NOT EXISTS tasks.company_tasks (
    id             BIGSERIAL PRIMARY KEY,
    company_id     BIGINT      NOT NULL,
    author_id      BIGINT      NOT NULL,
    responsible_id BIGINT      NOT NULL,
    title          TEXT        NOT NULL,
    description    TEXT        NOT NULL DEFAULT '',
    status         TEXT        NOT NULL DEFAULT 'new',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS company_tasks_company_id_idx ON tasks.company_tasks (company_id);
CREATE INDEX IF NOT EXISTS company_tasks_responsible_id_idx ON tasks.company_tasks (responsible_id);

CREATE TABLE IF NOT EXISTS tasks.personal_tasks (
    id          BIGSERIAL PRIMARY KEY,
    author_id   BIGINT      NOT NULL,
    title       TEXT        NOT NULL,
    description TEXT        NOT NULL DEFAULT '',
    status      TEXT        NOT NULL DEFAULT 'new',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS personal_tasks_author_id_idx ON tasks.personal_tasks (author_id);

CREATE TABLE IF NOT EXISTS files.files (
    id         BIGSERIAL PRIMARY KEY,
    key        TEXT        NOT NULL UNIQUE,
    name       TEXT        NOT NULL,
    type       TEXT        NOT NULL,
    size       BIGINT      NOT NULL,
    author_id  BIGINT      NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- Копии учитываются в квоте один раз даже после удаления оригинала.
    copy_of    BIGINT
);

CREATE INDEX IF NOT EXISTS files_author_id_idx ON files.files (author_id);

CREATE TABLE IF NOT EXISTS files.uploads (
    id         TEXT PRIMARY KEY,
    author_id  BIGINT      NOT NULL,
    name       TEXT        NOT NULL,
    type       TEXT        NOT NULL,
    size       BIGINT      NOT NULL CHECK (size >= 0),
    expires_at TIMESTAMPTZ NOT NULL,
    consumed   BOOLEAN     NOT NULL DEFAULT false
);

CREATE INDEX IF NOT EXISTS uploads_expiry_idx ON files.uploads (expires_at);
CREATE INDEX IF NOT EXISTS uploads_author_idx ON files.uploads (author_id) WHERE NOT consumed;

CREATE TABLE IF NOT EXISTS files.retired_objects (
    key        TEXT PRIMARY KEY,
    retired_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE INDEX IF NOT EXISTS retired_objects_time_idx ON files.retired_objects (retired_at);

CREATE TABLE IF NOT EXISTS notes.counters (
    profile_id  BIGINT PRIMARY KEY,
    last_number BIGINT NOT NULL
);

CREATE TABLE IF NOT EXISTS notes.folders (
    id                 BIGSERIAL PRIMARY KEY,
    profile_id         BIGINT NOT NULL REFERENCES notes.counters (profile_id) ON DELETE CASCADE,
    parent_id          BIGINT,
    name               TEXT   NOT NULL,
    deleted_at         TIMESTAMPTZ,
    original_parent_id BIGINT,
    marker             TEXT,
    UNIQUE (profile_id, id),
    FOREIGN KEY (profile_id, parent_id) REFERENCES notes.folders (profile_id, id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS active_folder_names ON notes.folders (profile_id, parent_id, name)
    NULLS NOT DISTINCT WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS folder_children ON notes.folders (profile_id, parent_id);

CREATE TABLE IF NOT EXISTS notes.notes (
    id                 BIGSERIAL PRIMARY KEY,
    profile_id         BIGINT       NOT NULL REFERENCES notes.counters (profile_id) ON DELETE CASCADE,
    title              TEXT         NOT NULL,
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    folder_id          BIGINT,
    deleted_at         TIMESTAMPTZ,
    original_folder_id BIGINT,
    file_id            BIGINT REFERENCES files.files (id),
    editable           BOOLEAN      NOT NULL DEFAULT true,
    preview            VARCHAR(100) NOT NULL DEFAULT '',
    FOREIGN KEY (profile_id, folder_id) REFERENCES notes.folders (profile_id, id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS notes_profile_id_idx ON notes.notes (profile_id, id DESC);
CREATE INDEX IF NOT EXISTS notes_folder_idx ON notes.notes (profile_id, folder_id, id DESC);
CREATE INDEX IF NOT EXISTS notes_file_idx ON notes.notes (file_id) WHERE file_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS notes_trash_idx ON notes.notes (profile_id, deleted_at DESC)
    WHERE deleted_at IS NOT NULL AND folder_id IS NULL;

-- Маркеры папок удаляются из S3 после фиксации транзакции.
CREATE TABLE IF NOT EXISTS notes.retired_objects (
    key        TEXT PRIMARY KEY,
    retired_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION notes.retire_marker() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO notes.retired_objects (key) VALUES (OLD.marker);
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

CREATE OR REPLACE TRIGGER retire_folder AFTER DELETE OR UPDATE OF marker ON notes.folders
    FOR EACH ROW WHEN (OLD.marker IS NOT NULL) EXECUTE FUNCTION notes.retire_marker();

CREATE TABLE IF NOT EXISTS chats.company_task_messages (
    id         BIGSERIAL PRIMARY KEY,
    task_id    BIGINT      NOT NULL,
    author_id  BIGINT      NOT NULL,
    text       TEXT        NOT NULL,
    file_id    BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS company_task_messages_task_id_idx ON chats.company_task_messages (task_id, id);
CREATE INDEX IF NOT EXISTS company_task_messages_file_idx ON chats.company_task_messages (file_id)
    WHERE file_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS chats.company_messages (
    id         BIGSERIAL PRIMARY KEY,
    company_id BIGINT      NOT NULL,
    author_id  BIGINT      NOT NULL,
    text       TEXT        NOT NULL,
    file_id    BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS company_messages_company_id_idx ON chats.company_messages (company_id, id);
CREATE INDEX IF NOT EXISTS company_messages_file_idx ON chats.company_messages (file_id)
    WHERE file_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS chats.direct_messages (
    id           BIGSERIAL PRIMARY KEY,
    author_id    BIGINT      NOT NULL,
    recipient_id BIGINT      NOT NULL,
    text         TEXT        NOT NULL,
    file_id      BIGINT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS direct_messages_author_idx ON chats.direct_messages (author_id, recipient_id, id);
CREATE INDEX IF NOT EXISTS direct_messages_recipient_idx ON chats.direct_messages (recipient_id, author_id, id);
CREATE INDEX IF NOT EXISTS direct_messages_file_idx ON chats.direct_messages (file_id)
    WHERE file_id IS NOT NULL;
