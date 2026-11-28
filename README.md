# nusapanel

Panel kontrol hosting web berbasis GUI untuk mengelola server Linux.

## Status

Scaffold awal menyediakan UI React dan API Go untuk mengunggah serta mengunduh file (disimpan privat, batas 25 MiB per file) dan membuat database PostgreSQL beserta role khusus. Ini fondasi pengembangan, **belum** panel hosting produksi lengkap dan belum mengonfigurasi domain, Nginx/Apache, DNS, PHP, atau TLS.

## Jalankan dengan Docker Compose

Prasyarat: Docker dan Docker Compose v2.

```sh
cp .env.example .env
# Ganti NUSAPANEL_API_TOKEN dan POSTGRES_PASSWORD dengan nilai acak yang kuat.
docker compose up --build
```

Buka http://localhost:8080 dan masukkan token API dari `.env`. Jangan commit `.env` atau membagikan token/password database. Untuk membuat token: `openssl rand -hex 32`.

Database baru diberi nama dari input, role-nya memakai suffix `_user`, dan password acak hanya ditampilkan sekali. API menghubungkan ke PostgreSQL administratif yang dikonfigurasi melalui `DATABASE_URL`; role tersebut harus boleh membuat role dan database. Gunakan hanya pada server yang Anda kelola. Batasi akses jaringan ke panel dengan firewall dan HTTPS/reverse proxy sebelum penggunaan jarak jauh.

## Pengembangan lokal

Backend membutuhkan Go 1.22+ dan PostgreSQL. Atur `NUSAPANEL_API_TOKEN`, `DATABASE_URL`, dan `UPLOAD_DIR`, lalu jalankan `go run ./backend` dari root. Untuk frontend, jalankan `cd frontend && npm install && npm run dev`; sesuaikan proxy API di `vite.config.js` jika backend bukan di `localhost:8080`.

## API

Semua endpoint `/api/*` selain `/api/health` memerlukan `Authorization: Bearer <token>`.

- `GET /api/health` — pemeriksaan kesehatan.
- `GET /api/files` — daftar file tersimpan.
- `POST /api/files` — multipart form dengan field `file`.
- `GET /api/files/{storedName}` — unduh sebagai attachment.
- `POST /api/databases` — JSON `{"name":"site_db"}`; nama hanya huruf kecil, angka, dan `_` (3–40 karakter).

Unggahan disimpan di volume privat dan tidak dieksekusi atau disajikan sebagai konten web. API hanya mendukung PostgreSQL pada scaffold ini. Jangan expose API ke internet tanpa TLS, kontrol akses pengguna, audit log, backup, dan hardening tambahan.

## Lisensi

Belum ditentukan.
