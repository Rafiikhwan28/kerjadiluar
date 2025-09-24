# KerjaDiluar Project

## Struktur
- `api-gateway/` → gerbang API, routing ke tiap service.
- `services/auth-service/` → login/register/JWT.
- `services/user-service/` → manajemen user.
- `services/job-service/` → lowongan kerja & lamaran.
- `sql/` → file migrasi database global.

## Cara jalanin
1. Buat DB `kerjadiluar_db` di PostgreSQL.
2. Jalankan SQL migrasi:
   ```bash
   psql -U postgres -d kerjadiluar_db -f sql/001_create_tables.sql
   psql -U postgres -d kerjadiluar_db -f sql/seed_data.sql# kerjadilur
