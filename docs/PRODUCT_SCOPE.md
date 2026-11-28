# Cakupan produk dan target dukungan

Dokumen ini menetapkan target desain NusaPanel. Target di bawah **belum merupakan dukungan implementasi**; repository masih pada scaffold yang dideskripsikan di README.

## Sistem operasi target

Dukungan rilis awal direncanakan untuk:

| Sistem | Target | Catatan |
|---|---|---|
| Ubuntu Server 22.04 LTS dan 24.04 LTS, amd64 | Target utama | Validasi versi paket dan upgrade pada matriks CI/VM sebelum rilis. |
| Debian 12 dan 13, amd64 | Target utama | Uji bersih dan upgrade sebelum menyatakan didukung. |
| CentOS Stream 9, amd64 | Target kompatibilitas | Validasi perbedaan SELinux, firewalld, systemd, dan paket. |
| Rocky Linux 9 / AlmaLinux 9, amd64 | Kandidat kompatibilitas | Dukungan resmi hanya setelah matriks uji lulus. |

CentOS Linux 7/8 sudah EOL dan tidak menjadi target. Arsitektur ARM64 dan versi OS di luar daftar belum dijanjikan. Sistem operasi tidak boleh diubah otomatis oleh panel.

## Kapabilitas hosting yang direncanakan

### Situs dan domain
- Tambah/ubah/nonaktifkan situs dengan domain FQDN tervalidasi.
- Root direktori terisolasi per situs, kepemilikan dan mode file ditetapkan eksplisit.
- Nginx sebagai reverse proxy/web server awal; Apache dapat menjadi opsi masa depan setelah matriks dukungan dan model konfigurasi aman ditetapkan.
- Konfigurasi dibuat dari template tervalidasi, diuji dengan pemeriksaan sintaks, lalu reload atomik. Jangan menimpa konfigurasi administrator yang tidak dikelola panel.

### DNS
- DNS bukan layanan bawaan yang mengubah zona tanpa izin. Awalnya, panel hanya menampilkan instruksi record A/AAAA/CNAME/TXT dan status resolusi.
- Integrasi provider DNS eksternal bersifat opt-in menggunakan token API terbatas per zona. Simpan secret terenkripsi, sediakan revoke/rotasi, dan audit setiap perubahan.
- Validasi kepemilikan domain sebelum provisioning TLS atau mengubah konfigurasi situs.

### TLS
- Integrasi ACME/Let's Encrypt direncanakan, dengan HTTP-01 dan DNS-01 hanya jika provider/plugin resmi dikonfigurasi.
- Jangan meminta atau menyimpan private key provider DNS yang tidak diperlukan. Simpan private key sertifikat dengan izin minimal; redaksi dari log, backup, dan UI.
- Renewal otomatis harus memantau expiry, memvalidasi konfigurasi sebelum reload, dan mempertahankan sertifikat aktif sebelumnya jika deployment gagal.

### Runtime PHP
- Target awal PHP-FPM versi yang tersedia dan masih didukung untuk distro yang dinyatakan, dengan versi per-site jika paket/isolasi memungkinkan.
- Satu pool dan akun OS terpisah per situs; jangan jalankan PHP sebagai root atau sebagai akun panel bersama.
- Daftar ekstensi dan batas resource eksplisit. Hindari pengeditan `php.ini` global yang berdampak ke tenant lain.

### Database hosting
- API panel internal tetap menggunakan PostgreSQL.
- Produk hosting direncanakan mendukung PostgreSQL dan MariaDB setelah adapter provisioning, kuota, autentikasi, backup/restore, dan pengujian isolasi siap. MySQL vendor-specific bukan target sampai dinyatakan terpisah.
- Setiap database pelanggan memakai role terpisah dengan hak minimum pada database terkait. Kredensial hanya tampil sekali atau dapat dirotasi melalui alur terautentikasi; tidak pernah dicatat ke log.
- Tidak ada SQL bebas/admin DB di endpoint provisioning.

## Arsitektur layanan yang direncanakan

- **Control plane**: UI React dan API Go untuk identitas, kebijakan tenant, job, audit, serta status host. Database control plane hanya menyimpan metadata/secrets terenkripsi, bukan file pelanggan.
- **Host agent**: koneksi keluar mTLS ke control plane agar tidak perlu port inbound agent di host. Sertifikat unik per node, rotasi dan pencabutan tersedia.
- **Job**: pesan berumur pendek, terikat node/tenant, idempotency key, nonce/expiry, validasi skema, izin eksplisit, hasil terstruktur, dan audit actor/request/result. Tolak replay dan job kedaluwarsa.
- **Privileged helper**: operasi istimewa kecil dan terpisah dengan allowlist fungsi bertipe. Tidak menerima command string, executable arbitrer, path bebas, template mentah, atau environment variable bebas. Validasi path melalui direktori yang dikelola dan proteksi symlink.
- **Provisioning**: render konfigurasi dari input tervalidasi, tulis ke file staging, jalankan validator executable tetap dengan argumen tetap, lalu atomik rename/reload. Operasi rollback jika validasi/reload gagal.
- **Isolasi**: user/group Linux per situs, filesystem permissions, service sandboxing, kuota, network policy dan SELinux/AppArmor bila tersedia. Control plane tidak memperoleh akses root host secara langsung.

## Kriteria sebelum rilis produksi

Semua OS/versi yang dinyatakan harus memiliki tes instalasi bersih, upgrade, rollback, reboot, kegagalan jaringan, dan pemulihan backup. Wajib tersedia threat model, security review eksternal, prosedur incident response, dokumentasi rotasi/revoke secret, metrics/alert, uji beban, backup restore drill, migrasi skema, SBOM, dependency/image patching, serta dukungan operasi dan kebijakan EOL.
