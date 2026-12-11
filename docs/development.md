# Development

Go 1.27.5 dipin di Mise, go.mod, CI, dan Docker builder. Tool CLI dipin menggunakan Go tool directives. Jalankan `make tools` untuk mengunduh dependency tools. Docker builder memakai digest tetap dan runtime Alpine menjalankan binary sebagai user `app`.

Alur feature dimulai dari OpenAPI, generation, domain dan consumer interfaces, use case, adapter PostgreSQL, adapter HTTP, provider module, serta pengujian sesuai seam. Generated request dan response types hanya digunakan di transport. Repository memakai pgq dengan placeholder PostgreSQL dan allowlist sort yang diperiksa sebelum query dibuat.

Unit test berada di samping source. Integration dan E2E memakai build tags agar unit test dapat berjalan tanpa service eksternal. Jalankan `make test-race` untuk unit race detection dan `go test -race -tags=integration ./tests/integration/...` untuk concurrency database. Coverage business dihitung secara agregat pada domain dan use case auth serta user dengan ambang 80%.

Konfigurasi menerima default, YAML opsional, Dotenv development eksplisit, dan OS environment dengan urutan prioritas tersebut. File YAML dipilih menggunakan `CONFIG_FILE`, Dotenv menggunakan `DOTENV_FILE`. Environment ditentukan sebelum memutuskan apakah Dotenv boleh dimuat.

Pembuatan migration menggunakan `make migrate-new name=description`. `make migrate-up`, `make migrate-down`, dan `make migrate-status` memakai environment `PG*`. API memeriksa versi schema minimum saat startup. Migration yang sudah diterapkan harus dipertahankan dan perubahan berikutnya menggunakan migration baru.

Untuk rollout multi-replika, terapkan HTTPS dan rate limit bersama pada gateway. Konfigurasi `TRUSTED_PROXIES` menerima daftar IP atau CIDR dipisahkan koma. Login, registrasi, dan refresh mempunyai budget per IP terpisah melalui `RATE_LOGIN`, `RATE_REGISTER`, serta `RATE_REFRESH`.

Aturan identitas dan sesi selengkapnya berada di [addendum PRD](PRD-decisions.md). Registrasi dapat mengungkap keberadaan email melalui perbedaan `201` dan `409`. Email merupakan identifier login dengan status kepemilikan yang belum terverifikasi. Provisioning admin dan pembersihan sesi dilakukan operator.
