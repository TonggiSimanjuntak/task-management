-- Data awal. Jalankan setelah schema.sql.
-- Password ketiga akun: password123

INSERT INTO users (name, username, password_hash) VALUES
    ('Tonggi Simanjuntak', 'tonggi', '$2a$10$rpMH.5uyKFz3O1dB73LjxO6nIATplxa7kJ0w6ov8CiMoLTGn9MKHy'),
    ('Andro Silitonga',   'andro',   '$2a$10$QTN7pplThRcRc0VIK8RIeu0rFu5g2oGEbKdCYEA9MMehBNvph4Cpy'),
    ('Ucok Tampubolon',   'ucok',   '$2a$10$GN9.XJ0enb/X7xMOIIPnEeLBoAdMmNZTv0zvPpr30bVXrBEEhKZki');

-- assignee_id: 1 = Tonggi, 2 = Andro, 3 = Ucok
INSERT INTO tasks (title, description, status, deadline, assignee_id) VALUES
    ('Desain halaman login',        'Buat rancangan tampilan halaman login.', 'done',        CURRENT_DATE - 2, 3),
    ('Membuat endpoint login',      'Endpoint login yang mengembalikan JWT.', 'in_progress', CURRENT_DATE,     1),
    ('Menulis dokumentasi Postman', 'Contoh request dan response.',           'todo',        CURRENT_DATE,     2),
    ('Membuat halaman daftar task', NULL,                                     'todo',        CURRENT_DATE + 3, 3),
    ('Menyiapkan README',           'Cara menjalankan proyek.',               'todo',        CURRENT_DATE + 7, 2);
