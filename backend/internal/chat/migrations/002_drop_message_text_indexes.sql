-- +goose Up
-- В базах, созданных прежней версией, остались индексы по тексту сообщений.
DROP INDEX IF EXISTS chats.company_task_messages_text_idx,
                     chats.personal_task_messages_text_idx,
                     chats.company_messages_text_idx,
                     chats.direct_messages_text_idx;

-- Удаляем расширение только из схемы чатов и только если оно больше никому не нужно.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_extension
        WHERE extname = 'pg_trgm' AND extnamespace = 'chats'::regnamespace
    ) THEN
        DROP EXTENSION pg_trgm RESTRICT;
    END IF;
EXCEPTION WHEN dependent_objects_still_exist THEN
    RAISE NOTICE 'pg_trgm используется другими объектами';
END;
$$;
-- +goose StatementEnd
