# Golang Backend Starter Kit 2.0.0

Baseline P0 disepakati melalui [addendum keputusan](PRD-decisions.md). Dokumen ini merangkum persyaratan implementasi dari PRD awal dan keputusan yang dikonfirmasi.

## Tujuan dan architecture

Starter kit menyediakan backend modular monolith, Clean Architecture, dan package by feature. Domain dan use case independen dari HTTP dan DI container. Samber/do v2 mengelola registrasi melalui provider dengan dependencies eksplisit, resolusi wajib saat startup, dan lifecycle resource bersama.

## Kontrak HTTP

OpenAPI 3.0.3 menjadi sumber kontrak. oapi-codegen menghasilkan model, strict Fiber v3 server, dan route registration. Generated source di-commit serta diperiksa drift melalui CI. Middleware OpenAPI menyediakan nilai body tervalidasi. Sonic menjadi codec JSON Fiber. Envelope sukses berisi `success`, `message`, `data`, serta `meta` untuk pagination. Envelope error berisi kode, pesan publik, detail field bila relevan, dan request ID. Status `204` mempunyai body kosong.

Endpoint publik adalah registrasi, login, refresh, liveness, serta readiness. Endpoint autentikasi meliputi logout dan `/auth/me`. Admin dapat membuat, membaca list, dan menghapus akun. Pembacaan serta perubahan profil membutuhkan ownership atau role admin.

## Infrastructure

Konfigurasi Koanf memiliki precedence default, YAML opsional, Dotenv development eksplisit, lalu OS environment. Secret diterima dari environment untuk staging dan production. Zerolog menyediakan structured JSON logging dan redaksi data sensitif. Native middleware Fiber menyediakan request ID, recover, security headers, CORS, logging, dan rate limit.

PostgreSQL memakai shared pgxpool dan query parameterized. pgq digunakan untuk filter dan pagination yang composable. Sorting memakai allowlist. Tern menyediakan migrasi sequential reversible yang dijalankan eksplisit. Database wajib sehat dan schema memenuhi versi minimum sebelum startup berhasil.

Redis menggunakan shared client dengan timeout, TTL, dan key namespaced. Cache-aside decorator melayani profil pemilik setelah pemeriksaan akun otoritatif. Cache failure memakai fallback PostgreSQL dan invalidasi berlangsung setelah commit. Readiness bergantung pada PostgreSQL. Liveness mencerminkan kemampuan proses menerima request.

## Akun dan sesi

Akun memakai UUID, email kanonis unik, profil publik, password hash, dan role terbatas. Registrasi selalu membuat role user. CLI operator menyediakan admin pertama dan admin tambahan. Penghapusan admin terakhir ditolak atomik. Penghapusan akun mencakup sesi melalui cascade.

Password memakai Argon2id, salt acak, normalisasi NFC, dan blocklist lokal. JWT HS256 memvalidasi signature, issuer, audience, expiration, token type, dan identitas sesi. Access token dan refresh token mempunyai tujuan terpisah. Rotasi refresh atomik, histori disimpan sebagai hash, serta reuse mencabut kemampuan refresh sesi. Batas refresh absolut dihitung dari login awal. Logout idempoten. Perintah maintenance membersihkan sesi kedaluwarsa dalam batch.

## Pengembangan dan deployment

Go 1.27.5, Mise, Makefile, pinned tools, go.sum, multi-stage Dockerfile, dan Compose menyediakan lingkungan reproducible. Runtime Alpine memakai user non-root, ca-certificates, dan tzdata. Target image adalah linux/amd64 serta linux/arm64. Compose fresh install menunggu migrasi selesai sebelum API ready. Shutdown mendrain request sebelum menutup resource.

## Penerimaan

Setup lokal ditargetkan maksimal 10 menit setelah prerequisites tersedia. Build, unit test, race detection, integration, E2E, generate-check, vet, lint, vulnerability scan, image build, dan smoke test wajib lulus. Coverage agregat domain dan use case minimal 80%. E2E menguji proses API dan provisioning admin, registrasi, login, profile update, refresh, reuse, logout, CRUD admin, serta penolakan izin pengguna biasa.

Microservices, Kubernetes, message broker, GraphQL, multi-tenancy, full RBAC administration, OAuth identity provider, dan frontend berada di luar scope awal. Perincian aturan, status error, TTL, dan batas operasional mengikuti addendum.
