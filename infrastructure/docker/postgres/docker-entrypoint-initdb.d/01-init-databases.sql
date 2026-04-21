-- Dijalankan hanya pada inisialisasi volume Postgres pertama kali.
-- Membuat database untuk service yang belum punya init script terpisah.
CREATE DATABASE auth_db;
CREATE DATABASE user_db;
CREATE DATABASE product_db;
CREATE DATABASE search_db;
