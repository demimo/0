-- +goose Up
SET LOCAL search_path TO notes;

CREATE TABLE folders (
    id BIGSERIAL PRIMARY KEY,
    profile_id BIGINT NOT NULL REFERENCES counters (profile_id) ON DELETE CASCADE,
    parent_id BIGINT,
    name TEXT NOT NULL,
    UNIQUE (profile_id, id),
    UNIQUE NULLS NOT DISTINCT (profile_id, parent_id, name),
    FOREIGN KEY (profile_id, parent_id) REFERENCES folders (profile_id, id) ON DELETE CASCADE
);

-- NULL обозначает корень, в том числе для уже существующих заметок.
ALTER TABLE notes ADD COLUMN folder_id BIGINT,
    ADD FOREIGN KEY (profile_id, folder_id) REFERENCES folders (profile_id, id) ON DELETE CASCADE;

CREATE INDEX notes_folder_idx ON notes (profile_id, folder_id, id DESC);
