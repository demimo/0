-- +goose Up
CREATE INDEX company_messages_file_idx ON chats.company_messages (file_id) WHERE file_id IS NOT NULL;
CREATE INDEX company_task_messages_file_idx ON chats.company_task_messages (file_id) WHERE file_id IS NOT NULL;
CREATE INDEX personal_task_messages_file_idx ON chats.personal_task_messages (file_id) WHERE file_id IS NOT NULL;
CREATE INDEX direct_messages_file_idx ON chats.direct_messages (file_id) WHERE file_id IS NOT NULL;
