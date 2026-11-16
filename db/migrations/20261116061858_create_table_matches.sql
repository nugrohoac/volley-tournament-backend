-- +goose Up
CREATE TABLE matches (
     id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
     tournament_id BIGINT UNSIGNED NOT NULL,
     first_team_id BIGINT UNSIGNED NOT NULL,
     second_team_id BIGINT UNSIGNED NOT NULL,
     round_name VARCHAR(100) NULL,
     referee_name VARCHAR(100) NULL,
     scheduled_at TIMESTAMP NOT NULL,
     best_of_sets TINYINT UNSIGNED NOT NULL DEFAULT 3,
     first_team_sets_won TINYINT UNSIGNED NOT NULL DEFAULT 0,
     second_team_sets_won TINYINT UNSIGNED NOT NULL DEFAULT 0,
     status VARCHAR(20) NOT NULL DEFAULT 'scheduled',

     created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
     created_by VARCHAR(100) NOT NULL DEFAULT '',
     updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
     updated_by VARCHAR(100) NOT NULL DEFAULT '',

     INDEX idx_matches_tournament_schedule (tournament_id, scheduled_at),
     INDEX idx_matches_tournament_status (tournament_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE matches;
