-- +goose Up
CREATE DATABASE volleyball_tournament
    CHARACTER SET utf8mb4
    COLLATE utf8mb4_unicode_ci;

-- +goose Down
DROP DATABASE volleyball_tournament;