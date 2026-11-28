# nusapanel

Panel kontrol hosting web berbasis GUI untuk mengelola server Linux.

## Status implementasi

Repo saat ini adalah fondasi aplikasi, **bukan panel hosting produksi penuh**. Yang tersedia: UI React, API Go bertoken, unggah/unduh privat (25 MiB), dan pembuatan database/role PostgreSQL. Lihat [cakupan produk](docs/PRODUCT_SCOPE.md) dan [model keamanan](docs/SECURITY.md) untuk target dan batas yang disepakati.

Belum tersedia implementasi pengelolaan domain, DNS, TLS, PHP, host Linux, multi-pengguna/RBAC, audit log, backup, atau agen. Dokumen cakupan menjelaskan target desain, bukan klaim fitur yang sudah berfungsi.

## Jalankan scaffold dengan Docker Compose

Prasyarat: Docker dan Docker Compose v2.

```sh
cp .env.example .env
openssl rand -hex 32
# Ganti NUSAPANEL_API_TOKEN dan POSTGRES_PASSWORD di .env dengan nilai acak kuat.
docker compose up --build
```

Buka http://127.0.0.1:8080 dan masukkan token API. Secara default port hanya di-bind ke loopback. Untuk akses jarak jauh, gunakan reverse proxy TLS terkelola; jangan expose langsung ke internet. Jangan commit `.env` atau membagikan token/password.

API terhubung ke PostgreSQL administratif; token API saat ini memberi wewenang besar untuk membuat database dan role. Lindungi token setara kredensial administrator, batasi jaringan, dan gunakan hanya di server yang Anda kelola. Password database baru hanya dikembalikan sekali di respons API/UI; simpan dengan aman.

## Pengembangan lokal

Backend membutuhkan Go 1.22+ dan PostgreSQL. Atur `NUSAPANEL_API_TOKEN` (minimal 32 karakter), `DATABASE_URL`, dan `UPLOAD_DIR`, lalu jalankan `go run ./backend` dari root. Tes backend: `go test ./...`.

Frontend membutuhkan Node.js. Jalankan `cd frontend && npm install && npm run dev`; Vite dev server perlu proxy `/api` ke API Go jika dijalankan pada port terpisah.

## API scaffold saat ini

Semua endpoint `/api/*` selain `/api/health` memerlukan `Authorization: Bearer <token>`.

- `GET /api/health` — pemeriksaan kesehatan aplikasi dan koneksi database.
- `GET /api/files` — daftar file tersimpan.
- `POST /api/files` — multipart form dengan field `file`.
- `GET /api/files/{storedName}` — unduh file sebagai attachment.
- `POST /api/databases` — JSON `{"name":"site_db"}`; nama huruf kecil, angka, `_` (3–40 karakter, dimulai huruf).

API hanya mendukung PostgreSQL saat ini. Role baru memiliki database terkait; sistem belum memiliki manajemen pengguna/tenant.

## Peringatan kesiapan produksi

Jangan gunakan scaffold sebagai layanan hosting publik/produksi. Sebelum itu, dibutuhkan implementasi dan pengujian autentikasi pengguna dan MFA, RBAC/isolasi tenant, rotasi kredensial, pembatasan laju, audit log, TLS, kebijakan backup/restore, kuota dan pemeriksaan upload, monitoring, hardening/deployment patch, review keamanan independen, serta agen host dengan operasi allowlist terbatas. NusaPanel tidak boleh menjalankan shell command bebas dari browser.

## Lisensi

Belum ditentukan.
