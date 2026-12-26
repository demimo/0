-- +goose Up
-- Метаданные вложений уже хранятся в files.files, сообщения сохраняют file_id.
ALTER TABLE chats.company_messages
    DROP COLUMN file_name, DROP COLUMN file_type, DROP COLUMN file_size;
ALTER TABLE chats.company_task_messages
    DROP COLUMN file_name, DROP COLUMN file_type, DROP COLUMN file_size;
ALTER TABLE chats.personal_task_messages
    DROP COLUMN file_name, DROP COLUMN file_type, DROP COLUMN file_size;
ALTER TABLE chats.direct_messages
    DROP COLUMN file_name, DROP COLUMN file_type, DROP COLUMN file_size;
