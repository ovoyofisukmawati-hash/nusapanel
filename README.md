# nusapanel

Panel kontrol hosting web berbasis GUI untuk mengelola server Linux.

## Status implementasi

Repo adalah fondasi aplikasi, **bukan panel hosting produksi penuh**. Tersedia UI React, API Go, unggah/unduh privat (25 MiB), dan pembuatan database/role PostgreSQL. API kini mendukung dua tingkat API key opsional: admin dan viewer. Lihat [cakupan produk](docs/PRODUCT_SCOPE.md), [model keamanan](docs/SECURITY.md), dan batas RBAC di bawah.

Belum tersedia pengelolaan domain, Nginx pada host, DNS, TLS/ACME, PHP-FPM, host Linux, agen, akun individual/session/MFA, multi-tenant, audit log, backup, atau MariaDB. Target dalam dokumen cakupan bukan klaim fitur yang sudah berfungsi.

## Jalankan scaffold dengan Docker Compose

Prasyarat: Docker dan Docker Compose v2.

```sh
cp .env.example .env
openssl rand -hex 32
# Ganti NUSAPANEL_API_TOKEN dan POSTGRES_PASSWORD di .env dengan nilai acak kuat.
# Opsional: buat token lain untuk NUSAPANEL_VIEWER_TOKEN; jangan gunakan token admin.
docker compose up --build
```

Buka http://127.0.0.1:8080 dan masukkan token admin. Port default hanya di-bind ke loopback. Untuk akses jarak jauh, gunakan reverse proxy TLS terkelola; jangan expose langsung ke internet. Jangan commit `.env` atau membagikan token/password.

## API key roles (scaffold, bukan autentikasi pengguna)

- `NUSAPANEL_API_TOKEN` wajib, minimal 32 karakter: admin, dapat mengakses semua endpoint.
- `NUSAPANEL_VIEWER_TOKEN` opsional, minimal 32 karakter dan berbeda dari token admin: hanya dapat memeriksa `GET /api/me` dan melihat nama/ukuran di `GET /api/files`.
- Unggah, unduh, dan pembuatan database memerlukan admin.
- `GET /api/health` tidak memerlukan token.

Keduanya adalah bearer secrets bersama, tidak ada user individual, tenant isolation, expiry, revocation per-user, login, MFA, audit actor, atau RBAC berbasis resource. Perlakukan token admin sebagai kredensial berhak tinggi. Rotasi dilakukan dengan mengganti environment secret dan restart service. Jangan gunakan fitur ini untuk panel publik atau menyebutnya production-ready.

## Pengembangan lokal

Backend membutuhkan Go 1.22+ dan PostgreSQL. Atur `NUSAPANEL_API_TOKEN`, `DATABASE_URL`, dan `UPLOAD_DIR`, lalu jalankan `go run ./backend` dari root. Tes backend: `go test ./...`.

Frontend membutuhkan Node.js: `cd frontend && npm install && npm run dev`; Vite dev server perlu proxy `/api` ke API Go jika dijalankan pada port terpisah.

## Endpoint

Endpoint `/api/*` selain `/api/health` menggunakan header `Authorization: Bearer <token>`.

- `GET /api/health` — pemeriksaan kesehatan.
- `GET /api/me` — mengembalikan role key saat ini.
- `GET /api/files` — daftar file tersimpan; viewer/admin.
- `POST /api/files` — multipart field `file`; admin.
- `GET /api/files/{storedName}` — unduh attachment; admin.
- `POST /api/databases` — JSON `{"name":"site_db"}`; admin.

API database hanya mendukung PostgreSQL. Role baru mempunyai database terkait, tetapi manajemen tenant dan kuota belum ada.

## Sebelum rilis produksi

Dibutuhkan identitas pengguna, MFA, sesi yang dapat dicabut, RBAC per tenant, rate limit dan audit, CSRF/CORS policy, HTTPS, backup/restore teruji, kuota upload, observability, review keamanan, dan agen host dengan operasi allowlist. Tidak boleh ada shell bebas dari browser.

## Lisensi

Belum ditentukan.
