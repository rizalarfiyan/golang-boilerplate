# Golang Backend Starter Kit

Backend modular monolith dengan Fiber v3, OpenAPI 3.0.3, samber/do v2, PostgreSQL, dan cache Redis opsional. Kontrak serta keputusan P0 berada di [addendum PRD](docs/PRD-decisions.md).

## Setup lokal

Prasyarat adalah Mise, GNU Make, Python 3, Docker Engine, dan Docker Compose v2.

```sh
make setup
```

Isi `POSTGRES_PASSWORD` dan `JWT_SECRET` pada `.env`. Password PostgreSQL lokal harus menggunakan karakter URL-safe. Buat secret JWT dengan `openssl rand -base64 32`. Untuk menjalankan binary dari host, sesuaikan `DATABASE_URL` dengan kredensial PostgreSQL tersebut.

```sh
make docker-up
curl http://localhost:8080/health/ready
```

Compose menunggu PostgreSQL sehat, menjalankan migrasi, lalu memulai API. Endpoint API menggunakan `/api/v1`. Redis tersedia melalui DNS service Compose dan dapat dinonaktifkan untuk aplikasi melalui `REDIS_ENABLED=false`.

## Admin pertama

```sh
docker compose exec api /app/admin -name 'Admin' -email admin@example.com
```

CLI meminta password melalui terminal dengan input tersembunyi. Password berlaku 15–128 karakter setelah normalisasi NFC dan diperiksa terhadap blocklist lokal. Operator mengetahui password awal akun yang dibuatnya. Provisioning dapat diulang dengan email baru untuk menambah admin.

Registrasi publik mengembalikan profil dan status `201`. Login melalui `/api/v1/auth/login` mengembalikan access token dan refresh token. Gunakan access token lewat `Authorization: Bearer`. Refresh menerima JSON `{"refresh_token":"..."}`.

## Pengembangan

```sh
make help
make generate
make check
```

Generated source di-commit dan berasal dari [OpenAPI](api/openapi.yaml). Edit schema lalu jalankan `make generate`. `make generate-check` mendeteksi perubahan schema yang belum digenerasi.

Untuk API yang berjalan dari host, buka port infrastructure secara eksplisit.

```sh
docker compose -f compose.yml -f compose.host.yml up -d postgres redis
export PGHOST=localhost PGPORT=5432 PGDATABASE=starter PGUSER=starter
read -s PGPASSWORD
export PGPASSWORD
make migrate-up
make run
```

`make run` mengaktifkan Dotenv secara eksplisit untuk development. OS environment memiliki prioritas tertinggi. Staging dan production menerima secret dari environment proses.

## Pengujian

Unit test memakai fake consumer interfaces. Integration dan E2E membutuhkan PostgreSQL terisolasi yang mengizinkan pembuatan database pengujian, serta Redis terisolasi.

```sh
export TEST_DATABASE_URL='postgres://starter:YOUR_TEST_PASSWORD@localhost:5432/starter?sslmode=disable'
export TEST_REDIS_ADDR=localhost:6379
make test-integration
make test-e2e
```

Setiap test membuat database baru dan menjalankan migrasi. E2E membangun serta menjalankan binary API dan CLI admin. CI menjalankan unit, race, integration, E2E, coverage, govulncheck, lint, serta smoke test image Alpine pada amd64 dan arm64.

## Operasi

Liveness berada di `/health/live`, readiness di `/health/ready`. PostgreSQL dan schema versi minimal 2 wajib tersedia saat startup. Redis opsional dan memakai fallback PostgreSQL. HTTPS diterminasi pada ingress staging dan production. Konfigurasikan trusted proxy secara eksplisit. Deployment multi-replika memerlukan rate limit bersama di gateway.

Jalankan pembersihan sesi melalui scheduler operator.

```sh
docker compose exec api /app/admin -action prune-sessions
```

Batas refresh dihitung dari login awal dengan default 168 jam. Setiap login menghasilkan sesi terpisah. Rotasi bersamaan dan reuse mencabut kemampuan refresh sesi itu. Klien perlu menserialkan refresh. Logout idempoten dan access token tetap dapat dipakai sampai expiration selama akun masih ada. Penggantian secret signing mengharuskan login ulang.

`make docker-down` mempertahankan volume PostgreSQL. Untuk production, jalankan job migrasi eksplisit sebelum mengganti binary. Rollback menggunakan tujuan versi eksplisit dan intent operator, misalnya `APP_ENV=production make migrate-down destination=1`.

Rincian architecture dan lifecycle tersedia dalam [architecture](docs/architecture.md) dan [development](docs/development.md).
