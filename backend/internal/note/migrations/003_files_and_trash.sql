-- +goose Up
SET LOCAL search_path TO notes;

-- В корзине только корни удалённых деревьев отсоединяются от родителей.
-- Исходная папка может быть окончательно удалена до восстановления.
ALTER TABLE folders
    DROP CONSTRAINT folders_profile_id_parent_id_name_key,
    ADD COLUMN deleted_at TIMESTAMPTZ,
    ADD COLUMN original_parent_id BIGINT;

CREATE UNIQUE INDEX active_folder_names ON folders (profile_id, parent_id, name)
    NULLS NOT DISTINCT WHERE deleted_at IS NULL;
CREATE INDEX folder_children ON folders (profile_id, parent_id);

ALTER TABLE notes
    ADD COLUMN deleted_at TIMESTAMPTZ,
    ADD COLUMN original_folder_id BIGINT,
    ADD COLUMN file_id BIGINT REFERENCES files.files (id),
    ADD CHECK (file_id IS NULL OR content = '');

CREATE INDEX notes_file_idx ON notes (file_id) WHERE file_id IS NOT NULL;
CREATE INDEX notes_trash_idx ON notes (profile_id, deleted_at DESC)
    WHERE deleted_at IS NOT NULL AND folder_id IS NULL;
