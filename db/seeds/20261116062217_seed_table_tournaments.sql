-- +goose Up
INSERT INTO tournaments (id, name, description, location, start_date, end_date, status, created_by, updated_by)
VALUES (1, 'Turnamen Voli Antar RT 2026', 'Turnamen bola voli persahabatan antar warga RT 01 - RT 08', 'Lapangan Utama RW 05', '2026-11-15', '2026-11-30', 'UPCOMING', 'system', 'system');

-- +goose Down
SELECT 'down SQL query';
