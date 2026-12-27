-- +goose Up
CREATE INDEX profiles_avatar_idx ON users.profiles (avatar_file_id) WHERE avatar_file_id IS NOT NULL;
