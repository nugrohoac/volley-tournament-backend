-- +goose Up
INSERT INTO players (team_id, name, nick_name, jersey_number, created_by, updated_by) VALUES
-- Team 1: RT 01
(1, 'Ahmad Fauzi',      'Fauzi',   1, 'system', 'system'),
(1, 'Rizky Pratama',    'Rizky',   2, 'system', 'system'),
(1, 'Dimas Saputra',    'Dimas',   3, 'system', 'system'),
(1, 'Andi Hermawan',    'Andi',    4, 'system', 'system'),
(1, 'Bayu Setiawan',    'Bayu',    5, 'system', 'system'),
(1, 'Cahyo Nugroho',    'Cahyo',   6, 'system', 'system'),
(1, 'Dani Ramdani',     'Dani',    7, 'system', 'system'),

-- Team 2: RT 02
(2, 'Eri Susanto',      'Eri',     1, 'system', 'system'),
(2, 'Farhan Maulana',   'Farhan',  2, 'system', 'system'),
(2, 'Gilang Ramadhan',  'Gilang',  3, 'system', 'system'),
(2, 'Hadi Kusuma',      'Hadi',    4, 'system', 'system'),
(2, 'Ilham Akbar',      'Ilham',   5, 'system', 'system'),
(2, 'Joko Susilo',      'Joko',    6, 'system', 'system'),
(2, 'Kurnia Sandi',     'Sandi',   7, 'system', 'system'),

-- Team 3: RT 03
(3, 'Lukman Hakim',     'Lukman',  1, 'system', 'system'),
(3, 'Miftahul Huda',    'Miftah',  2, 'system', 'system'),
(3, 'Nanda Putra',      'Nanda',   3, 'system', 'system'),
(3, 'Oki Setiawan',     'Oki',     4, 'system', 'system'),
(3, 'Panji Asmoro',     'Panji',   5, 'system', 'system'),
(3, 'Qomarudin',        'Qomar',   6, 'system', 'system'),
(3, 'Reza Pahlevi',     'Reza',    7, 'system', 'system'),

-- Team 4: RT 04
(4, 'Satria Wibawa',    'Satria',  1, 'system', 'system'),
(4, 'Taufik Hidayat',   'Taufik',  2, 'system', 'system'),
(4, 'Umar Faruq',       'Umar',    3, 'system', 'system'),
(4, 'Vino Bastian',     'Vino',    4, 'system', 'system'),
(4, 'Wahyu Hidayat',    'Wahyu',   5, 'system', 'system'),
(4, 'Yudi Pratama',     'Yudi',    6, 'system', 'system'),
(4, 'Zainal Abidin',    'Zainal',  7, 'system', 'system'),

-- Team 5: RT 05
(5, 'Arif Budiman',     'Arif',    1, 'system', 'system'),
(5, 'Bambang Pamungkas','Bambang', 2, 'system', 'system'),
(5, 'Chandra Wijaya',   'Chandra', 3, 'system', 'system'),
(5, 'Dodi Sudrajat',    'Dodi',    4, 'system', 'system'),
(5, 'Evan Dimas',       'Evan',    5, 'system', 'system'),
(5, 'Feri Irawan',      'Feri',    6, 'system', 'system'),
(5, 'Galih Ginanjar',   'Galih',   7, 'system', 'system'),

-- Team 6: RT 06
(6, 'Hendra Setiawan',  'Hendra',  1, 'system', 'system'),
(6, 'Irfan Bachdim',    'Irfan',   2, 'system', 'system'),
(6, 'Johan Cruyff',     'Johan',   3, 'system', 'system'),
(6, 'Kevin Sanjaya',    'Kevin',   4, 'system', 'system'),
(6, 'Lutfi Agizal',     'Lutfi',   5, 'system', 'system'),
(6, 'Mario Gomez',      'Mario',   6, 'system', 'system'),
(6, 'Naufal Azhar',     'Naufal',  7, 'system', 'system'),

-- Team 7: RT 07
(7, 'Oscar Lawalata',   'Oscar',   1, 'system', 'system'),
(7, 'Putra Siregar',    'Putra',   2, 'system', 'system'),
(7, 'Rafi Ahmad',       'Rafi',    3, 'system', 'system'),
(7, 'Surya Saputra',    'Surya',   4, 'system', 'system'),
(7, 'Tegar Septian',    'Tegar',   5, 'system', 'system'),
(7, 'Ujang Rambo',      'Ujang',   6, 'system', 'system'),
(7, 'Vicky Prasetyo',   'Vicky',   7, 'system', 'system'),

-- Team 8: RT 08
(8, 'Wawan Hendrawan',  'Wawan',   1, 'system', 'system'),
(8, 'Yoga Pratama',     'Yoga',    2, 'system', 'system'),
(8, 'Zulkifli Hasan',   'Zul',     3, 'system', 'system'),
(8, 'Aditya Nugraha',   'Adit',    4, 'system', 'system'),
(8, 'Bagas Kaffa',      'Bagas',   5, 'system', 'system'),
(8, 'Bagus Kahfi',      'Bagus',   6, 'system', 'system'),
(8, 'Cakra Khan',       'Cakra',   7, 'system', 'system');

-- +goose Down
SELECT 'down SQL query';
