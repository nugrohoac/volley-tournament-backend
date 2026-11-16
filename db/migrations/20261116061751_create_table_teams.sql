-- +goose Up
CREATE TABLE teams (
   id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
   tournament_id BIGINT UNSIGNED NOT NULL,
   name VARCHAR(100) NOT NULL,
   neighborhood VARCHAR(50) NULL,
   logo VARCHAR(255) NULL,
   manager_name VARCHAR(150) NULL,
   manager_phone VARCHAR(30) NULL,

   created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
   created_by VARCHAR(100) NOT NULL DEFAULT '',
   updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
   updated_by VARCHAR(100) NOT NULL DEFAULT '',

   INDEX idx_teams_tournament_id (tournament_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE teams;
