-- +goose Up
SET LOCAL search_path TO notes;

-- На время переноса старый текст остаётся доступен. После успешного PUT
-- запись содержит только превью и ссылку, в том числе для пустой заметки.
ALTER TABLE notes
    ADD COLUMN editable boolean NOT NULL DEFAULT true,
    ADD COLUMN preview varchar(100) NOT NULL DEFAULT '';
UPDATE notes SET editable = (file_id IS NULL), preview = left(content, 100);
ALTER TABLE folders ADD COLUMN marker text;

-- Удалять заменённые объекты можно только после фиксации транзакции.
CREATE TABLE retired_objects (
    key text PRIMARY KEY,
    retired_at timestamptz NOT NULL DEFAULT clock_timestamp()
);

-- +goose StatementBegin
CREATE FUNCTION retire_marker() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO notes.retired_objects (key) VALUES (OLD.marker);
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER retire_folder AFTER DELETE OR UPDATE OF marker ON folders
    FOR EACH ROW WHEN (OLD.marker IS NOT NULL) EXECUTE FUNCTION retire_marker();
