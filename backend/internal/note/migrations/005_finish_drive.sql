-- +goose Up
-- Не удаляем текст, пока все записи (включая корзину) не перенесены в S3.
LOCK TABLE notes.notes, notes.folders IN ACCESS EXCLUSIVE MODE;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM notes.notes n LEFT JOIN files.files f ON f.id=n.file_id
        WHERE n.content <> '' OR f.key IS NULL OR f.key NOT LIKE 'drive/%'
    ) OR EXISTS (SELECT 1 FROM notes.folders WHERE marker IS NULL) THEN
        RAISE EXCEPTION 'Перенос заметок в S3 не завершён. Сначала запустите версию 7d1e1de, см. backend/README.md';
    END IF;
END;
$$;
-- +goose StatementEnd

ALTER TABLE notes.notes DROP COLUMN content;
