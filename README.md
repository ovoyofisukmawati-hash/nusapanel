# nusapanel

Panel kontrol hosting web berbasis GUI untuk mengelola server Linux.

## Status implementasi

Fondasi menyediakan UI React, API Go, unggah/unduh privat (25 MiB), dan pembuatan database/role PostgreSQL. Login memakai email/kata sandi bcrypt dan sesi server-side. Tahap terbaru menambahkan TOTP MFA opsional dan rotasi sesi. Ini **bukan autentikasi produksi atau panel hosting siap produksi**.

Belum tersedia tenant isolation/RBAC per tenant, recovery codes, reset password, MFA enforcement, admin user management, audit log, backup/restore automation, host agent, domain/Nginx, DNS, TLS/ACME, PHP-FPM, atau MariaDB. Baca `docs/MFA_SESSION_STATUS.md`, `docs/PRODUCT_SCOPE.md`, dan `docs/SECURITY.md` untuk batasan.

## Menjalankan lokal dengan Docker Compose

1. Salin `.env.example` menjadi `.env`.
2. Tetapkan nilai acak untuk `POSTGRES_PASSWORD` dan kata sandi admin awal (minimal 14 karakter).
3. Jalankan `docker compose up --build`.
4. Untuk localhost HTTP saja, set `NUSAPANEL_COOKIE_SECURE=false`; gunakan default `true` di belakang HTTPS. Jangan expose port panel langsung ke internet.

Buka http://127.0.0.1:8080 jika menggunakan HTTP lokal. Jangan commit `.env` atau membagikan secret. Bootstrap membuat admin hanya jika email belum ada; environment password tidak mereset akun tersimpan.

Untuk MFA, atur `NUSAPANEL_MFA_ENCRYPTION_KEY` ke output `openssl rand -hex 32`. Simpan sebagai secret terpisah dari database dan buat backup aman.

## API utama

- `POST /api/auth/login` — JSON email/password, plus `mfaCode` jika MFA aktif.
- `POST /api/auth/logout` — invalidasi sesi; CSRF diwajibkan untuk cookie.
- `POST /api/auth/session/rotate` — rotasi sesi dan token CSRF.
- `POST /api/auth/mfa/setup`, `/enable`, `/disable` — TOTP enrollment/management; CSRF diwajibkan.
- `GET /api/me`, `GET /api/health`.
- `GET /api/files`, `POST /api/files`, `GET /api/files/{storedName}`.
- `POST /api/databases` — buat PostgreSQL database dan role.

API key admin/viewer masih tersedia sebagai kompatibilitas jika environment key disetel. Key bersama tidak memiliki identitas pengguna, tenant, atau perlindungan CSRF. Batasi penggunaan ke lingkungan pengembangan.

## Pengujian dan kesiapan produksi

Jalankan `go test ./...` untuk unit test yang tersedia. Integrasi PostgreSQL, threat model review, backup/restore drill, pengujian OS, dan review keamanan independen belum dilakukan. Jangan klaim siap produksi sampai seluruh fitur/kontrol dilaksanakan dan semua tes/review tersebut lulus. Shell bebas dari browser dilarang.
