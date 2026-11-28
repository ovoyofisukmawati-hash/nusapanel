# Model keamanan

## Kondisi sekarang

Scaffold menggunakan satu bearer token admin bersama, tidak memiliki user/session/RBAC atau audit log, dan API database memakai kredensial PostgreSQL yang dapat membuat role/database. Unggahan disimpan sebagai file privat dan diunduh sebagai attachment. Ini belum memadai untuk panel multi-pengguna atau layanan publik.

Jalankan hanya di host yang dikelola, bind ke loopback di belakang TLS terkelola, batasi akses jaringan, lindungi `.env`, dan jangan masukkan data penting sebelum ada backup/pemulihan yang diuji. Token saat ini bersifat admin; semua orang yang memegang token dapat mengakses seluruh endpoint yang ada.

## Batas keamanan target

1. **Identitas dan hak akses**: akun individual, MFA untuk administrator, sesi singkat, revokasi, RBAC dan otorisasi tenant/node pada setiap request. Hindari token bersama; secret tidak muncul di URL atau log.
2. **Operasi host**: tidak ada terminal/shell bebas, `sudo` umum, eksekusi skrip unggahan, atau API yang menerima command line. Operasi hanya fungsi allowlist dengan input bertipe, validasi sisi server dan kebijakan yang dievaluasi ulang di host.
3. **Agen**: mTLS mutual, identitas node unik, sertifikat dapat dicabut/dirotasi, egress-only, payload bertanda tangan/nonce/expiry, replay protection, least privilege dan audit end-to-end. Privileged helper harus sekecil mungkin dan tidak menerima argumen arbitrer.
4. **Filesystem**: root per tenant/site, canonical path di dalam direktori yang dikelola, no-follow symlink, izin ketat, batas ukuran/kuota, nama storage acak, tidak pernah menyajikan upload sebagai HTML/PHP. Uji traversal, symlink race, MIME confusion, disk exhaustion dan malware policy.
5. **Database**: role runtime per pelanggan, database terpisah, hak minimum, password acak/rotasi, secret terenkripsi dengan KMS atau mekanisme host setara, dan tidak ada hak superuser untuk aplikasi pelanggan. Query utility hanya dibangun dari identifier tervalidasi dan helper quoting yang benar.
6. **Kredensial provider**: scope terbatas per zona/layanan, enkripsi saat tersimpan, akses hanya saat diperlukan, redaksi log, expiry dan revoke/rotation.
7. **Web/API**: TLS wajib untuk akses jarak jauh, rate limit, batas body/timeouts, CORS ketat, CSRF protection yang sesuai autentikasi, CSP, proteksi brute force, validasi input, error non-sensitif dan audit trail append-only.
8. **Operasi**: backup terenkripsi dengan restore drill, patching terjadwal, SBOM, secret rotation, monitoring, alert dan prosedur insiden. Jangan klaim keamanan/produksi sebelum review dan uji independen.

## Model ancaman minimum

Lindungi dari pengguna panel tanpa izin, tenant yang mencoba membaca resource tenant lain, request/job replay, path traversal dan symlink escape, file upload berbahaya, penggunaan disk berlebih, pencurian token/provider credentials, kesalahan konfigurasi web server, dan kompromi satu situs yang mencoba mengambil alih host atau control plane.

Kompromi root host atau control plane dapat melampaui batas aplikasi; mitigasi yang dibutuhkan mencakup segmentasi, backup offline/immutable, identitas node yang dapat dicabut, audit eksternal dan respons insiden. Jangan menyatakan agen sebagai sandbox sempurna.
