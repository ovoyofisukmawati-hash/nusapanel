# nusapanel

Panel kontrol hosting web berbasis GUI untuk mengelola server Linux.

## Status dan batasan

Repository ini menyediakan fondasi aplikasi, bukan sistem hosting produksi penuh. Implementasi saat ini mendukung upload/download file privat (batas 25 MiB) serta pembuatan database dan role PostgreSQL melalui API bertoken. Belum tersedia pengelolaan domain/virtual host, Nginx/Apache di host, DNS, PHP runtime, sertifikat TLS otomatis, akun multi-pengguna/RBAC, penghapusan/backup database, pemantauan, audit log, maupun agen host yang aman. Jangan gunakan sebagai panel hosting publik/produksi sebelum fitur dan kontrol operasional tersebut dirancang, diimplementasikan, dan diuji.

API tidak menjalankan shell command dan tidak memasang atau mengubah layanan host Linux. Upload tidak disajikan sebagai konten web dan file diunduh sebagai attachment.

## Jalankan dengan Docker Compose

Prasyarat: Docker dan Docker Compose v2.

```sh
cp .env.example .env
# Buat nilai acak untuk kedua rahasia, lalu ganti placeholder di .env:
openssl rand -hex 32
# Edit .env dan atur NUSAPANEL_API_TOKEN serta POSTGRES_PASSWORD.
docker compose up --build
```

Buka http://127.0.0.1:8080 dan masukkan token API. Secara default port hanya di-bind ke loopback. Untuk akses jarak jauh, biarkan aplikasi di loopback dan tempatkan reverse proxy TLS terkelola di depan; jangan ubah bind ke alamat publik tanpa menambahkan TLS, firewall, autentikasi pengguna, dan kontrol akses yang sesuai. Jangan commit `.env` atau membagikan token/password.

API terhubung ke PostgreSQL administratif yang dikonfigurasi lewat `DATABASE_URL`; role tersebut memiliki hak membuat database dan role, sehingga token API memberi wewenang administratif yang besar. Lindungi token setara kredensial root, batasi jaringan, dan gunakan hanya di server yang Anda kelola. Password database yang baru dibuat hanya dikembalikan sekali di respons API/UI; simpan dengan aman.

## Pengembangan lokal

Backend membutuhkan Go 1.22+ dan PostgreSQL. Atur `NUSAPANEL_API_TOKEN` (minimal 32 karakter), `DATABASE_URL`, dan `UPLOAD_DIR`, lalu jalankan `go run ./backend` dari root. Tes backend: `go test ./...`.

Untuk frontend, jalankan `cd frontend && npm install && npm run dev`; Vite dev server perlu proxy `/api` ke API Go jika dijalankan pada port terpisah.

## API

Semua endpoint `/api/*` selain `/api/health` memerlukan `Authorization: Bearer <token>`.

- `GET /api/health` — pemeriksaan kesehatan aplikasi dan koneksi database.
- `GET /api/files` — daftar file tersimpan.
- `POST /api/files` — multipart form dengan field `file`.
- `GET /api/files/{storedName}` — unduh file sebagai attachment.
- `POST /api/databases` — JSON `{"name":"site_db"}`; nama hanya huruf kecil, angka, dan `_` (3–40 karakter, dimulai huruf).

Database baru diberi role login bernama `<nama>_user` dengan password acak. Role memiliki database tersebut, bukan hak administratif global. API saat ini hanya mendukung PostgreSQL.

## Sebelum disebut siap produksi

Minimal diperlukan: identitas pengguna dan MFA/SSO, RBAC per tenant, rotasi/revokasi token, pembatasan laju dan audit log, perlindungan CSRF sesuai model autentikasi, HTTPS, kebijakan backup/restore teruji, pemindaian dan kuota unggahan, pemantauan/alerting, migrasi serta strategi pemulihan database, image/SBOM dan patching teratur, review keamanan independen, serta isolasi agen host dengan allowlist operasi sempit. Fitur pengelolaan host harus menggunakan API terstruktur/agen berizin minimum—bukan shell bebas dari browser.

## Lisensi

Belum ditentukan.
