-- +goose Up
INSERT INTO matches (
    id, tournament_id, first_team_id, second_team_id,
    round_name, referee_name, scheduled_at,
    best_of_sets, first_team_sets_won, second_team_sets_won, status,
    created_by, updated_by
) VALUES
-- Babak 8 Besar (Quarterfinals) - Hari 1 (2026-11-15) - Sudah Selesai
(1, 1, 1, 2,'QUARTERFINAL', 'Pak Herman',   '2026-11-15 15:00:00', 3, 2, 0, 'completed', 'system', 'system'), -- RT 01 vs RT 02 -> Winner: RT 01 (2-0)
(2, 1, 3, 4,'QUARTERFINAL', 'Pak Suryadi',  '2026-11-15 16:30:00', 3, 1, 2, 'completed', 'system', 'system'), -- RT 03 vs RT 04 -> Winner: RT 04 (1-2)
(3, 1, 5, 6,'QUARTERFINAL', 'Pak Herman',   '2026-11-15 19:00:00', 3, 2, 1, 'completed', 'system', 'system'), -- RT 05 vs RT 06 -> Winner: RT 05 (2-1)
(4, 1, 7, 8,'QUARTERFINAL', 'Pak Suryadi',  '2026-11-15 20:30:00', 3, 0, 2, 'completed', 'system', 'system'), -- RT 07 vs RT 08 -> Winner: RT 08 (0-2)

-- Babak Semifinal - Hari 2 (2026-11-16)
(5, 1, 1, 4, 'SEMIFINAL', 'Pak Darmawan', '2026-11-16 19:00:00', 3, 2, 1, 'completed',   'system', 'system'), -- RT 01 vs RT 04 -> Winner: RT 01 (2-1)
(6, 1, 5, 8, 'SEMIFINAL', 'Pak Herman',   '2026-11-16 20:30:00', 3, 1, 0, 'in_progress', 'system', 'system'), -- RT 05 vs RT 08 -> Sedang berlangsung (1-0)

-- Babak Final - Hari 3 (2026-11-17)
(7, 1, 1, 5, 'FINAL',     'Pak Darmawan', '2026-11-17 20:00:00', 5, 0, 0, 'scheduled',   'system', 'system'); -- RT 01 vs Pemenang SF2 -> Belum mulai

-- +goose Down
SELECT 'down SQL query';
