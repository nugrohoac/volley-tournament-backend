-- +goose Up
INSERT INTO teams (id, tournament_id, name, neighborhood, logo, manager_name, manager_phone, created_by, updated_by) VALUES
(1, 1, 'Garuda RT 01',   'RT 01', NULL, 'Budi Santoso',    '081234567801', 'system', 'system'),
(2, 1, 'Rajawali RT 02', 'RT 02', NULL, 'Agus Salim',      '081234567802', 'system', 'system'),
(3, 1, 'Elang RT 03',    'RT 03', NULL, 'Hendra Wijaya',   '081234567803', 'system', 'system'),
(4, 1, 'Banteng RT 04',  'RT 04', NULL, 'Slamet Riyadi',   '081234567804', 'system', 'system'),
(5, 1, 'Harimau RT 05',  'RT 05', NULL, 'Dedi Kurniawan',  '081234567805', 'system', 'system'),
(6, 1, 'Kijang RT 06',   'RT 06', NULL, 'Eko Prasetyo',    '081234567806', 'system', 'system'),
(7, 1, 'Macan RT 07',    'RT 07', NULL, 'Fajar Nugroho',   '081234567807', 'system', 'system'),
(8, 1, 'Singa RT 08',    'RT 08', NULL, 'Gunawan Wibisono','081234567808', 'system', 'system');

-- +goose Down
SELECT 'down SQL query';
