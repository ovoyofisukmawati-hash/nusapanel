# nusapanel

Panel kontrol hosting web berbasis GUI untuk mengelola server Linux.

## Status implementasi

Fondasi aplikasi menyediakan UI React, API Go, unggah/unduh privat (25 MiB), dan pembuatan database/role PostgreSQL. Tahap ini menambahkan login pengguna berbasis email/kata sandi, sesi server-side dengan cookie HttpOnly, dan peran admin/viewer dasar. Ini **bukan autentikasi produksi atau panel hosting siap produksi**: belum ada MFA, alur reset/undangan pengguna, manajemen akun UI, tenant isolation, rate limiting, audit log, atau review keamanan.

Belum tersedia pengelolaan domain/Nginx host, DNS, TLS/ACME, PHP-FPM, agen host, atau MariaDB. Rencana ada di `docs/PRODUCT_SCOPE.md`; target dokumentasi bukan fitur yang sudah berfungsi.

## Menjalankan lokal dengan Docker Compose

1. Salin `.env.example` menjadi `.env`.
2. Tetapkan nilai acak untuk `POSTGRES_PASSWORD` dan kata sandi admin awal (minimal 14 karakter). Contoh token: `openssl rand -hex 32`.
3. Set `NUSAPANEL_BOOTSTRAP_ADMIN_EMAIL` dan `NUSAPANEL_BOOTSTRAP_ADMIN_PASSWORD` di `.env`.
4. Jalankan `docker compose up --build`.
5. Untuk penggunaan lokal HTTP saja, set `NUSAPANEL_COOKIE_SECURE=false`; gunakan nilai `true` (default Compose) di belakang HTTPS. Jangan expose port panel langsung ke internet.

Buka http://127.0.0.1:8080 jika menggunakan konfigurasi lokal HTTP. Untuk akses jarak jauh, wajib reverse proxy HTTPS dan firewall. Jangan commit `.env` atau membagikan secret.

Bootstrap membuat akun admin hanya jika email belum ada. Mengubah environment password **tidak** mereset akun yang sudah tersimpan. Implementasi saat ini belum mempunyai prosedur aman reset password; gunakan hanya pada environment development/staging dan rencanakan mekanisme pemulihan sebelum produksi.

## Autentikasi dan batas peran

Login menyimpan hash bcrypt kata sandi, membuat session acak dengan hash token di PostgreSQL, dan mengirim cookie `HttpOnly`, `SameSite=Strict`, berumur 8 jam. Mutasi lewat session perlu token CSRF yang dikirim pada header `X-CSRF-Token`. Cookie `Secure` aktif secara default (Compose); matikan hanya untuk localhost HTTP.

`NUSAPANEL_API_TOKEN` opsional untuk kompatibilitas admin API key dan minimal 32 karakter jika digunakan. `NUSAPANEL_VIEWER_TOKEN` opsional key bersama read-only. API key tidak memakai sesi/csrf dan tidak memiliki identitas individual; jangan gunakan sebagai pengganti akun.

- Admin: semua operasi scaffold yang ada.
- Viewer: `GET /api/me` dan daftar file; tidak dapat unggah, unduh, atau membuat database.
- Semua user melihat resource global yang sama. Tenant/resource isolation belum dibuat.

Belum ada rate limit login, MFA, email verification, password reset, session listing/revocation UI, invitation, atau provisioning user kedua. Karena itu batasi akses dan jangan anggap aman untuk layanan publik.

## API utama

- `POST /api/auth/login` — JSON `{"email":"admin@example.com","password":"..."}`; mengembalikan role dan CSRF token serta memasang cookie.
- `POST /api/auth/logout` — invalidasi sesi; memerlukan CSRF token.
- `GET /api/me` — role sesi/key saat ini.
- `GET /api/health` — pemeriksaan kesehatan.
- `GET /api/files`, `POST /api/files`, `GET /api/files/{storedName}` — file privat.
- `POST /api/databases` — buat PostgreSQL database dan role.

Tes backend: `go test ./...`. Backend membutuhkan Go 1.22+ dan PostgreSQL.

## Keamanan sebelum produksi

Tambahkan MFA, rate limiting/brute-force protection, alur reset dan rotasi sesi, pengelolaan user/RBAC per tenant, audit append-only, backup dan restore drill, kuota upload, observability, review keamanan independen, hardening host, dan agen operasi allowlist. Tidak boleh ada shell bebas dari browser. Jangan klaim siap produksi sebelum seluruh kontrol diuji.
