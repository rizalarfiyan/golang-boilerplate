# Architecture

Application menggunakan package by feature dengan composition root di `internal/app`. Provider samber/do menghubungkan repository interfaces, service, adapter, dan resource bersama. Seluruh dependency wajib di-resolve sebelum listener menerima traffic. Provider dapat memakai `do.MustInvoke`, sedangkan kegagalan startup diterima sebagai error pada pemanggilan `do.Invoke` di composition root.

```mermaid
flowchart TD
    Client --> Fiber
    Fiber --> NativeMiddleware[Native middleware]
    NativeMiddleware --> OpenAPI[OpenAPI validation]
    OpenAPI --> Generated[Generated strict router]
    Generated --> Handler[HTTP adapter]
    Handler --> User[User service]
    Handler --> Auth[Auth service]
    Auth --> User
    Auth --> Sessions[Session repository]
    User --> Repository[User repository]
    User --> Cached[Profile cache decorator]
    Cached --> Redis
    Cached --> Repository
    Repository --> PostgreSQL
    Sessions --> PostgreSQL
```

Domain memakai standard library. Use case mengonsumsi interfaces dan tipe domain. Generated API models dipetakan di HTTP adapter. Container hanya dipakai pada provider, composition root, dan entry point operator.

Akun dan profil berbagi UUID dan satu row `users`. Password hash hanya dibaca melalui kontrak kredensial. Pembuatan akun atomik menggunakan satu INSERT. Database mengendalikan email uniqueness dan role values. Penghapusan admin terakhir diserialkan dengan advisory transaction lock.

Setiap login membuat satu `sessions` dan refresh token awal secara atomik. Histori hash refresh berada di `session_refresh_tokens`. Rotasi mengunci sesi sebelum memeriksa token lama. Reuse mengubah revocation dalam transaksi yang di-commit sebelum `401` dikembalikan. Penghapusan akun menghapus sesi dan histori melalui foreign key cascade.

Pemeriksaan identitas dan role membaca PostgreSQL pada setiap request terlindungi. Cache profil hanya melayani pembacaan pemilik setelah pemeriksaan tersebut. Kegagalan invalidasi dapat meninggalkan nama lama sampai TTL. PostgreSQL tetap menjadi sumber data otoritatif.

Context request memiliki deadline yang diteruskan ke repository. Handler menyelesaikan pekerjaan secara kooperatif sebelum response dikirim. SIGTERM menghentikan penerimaan request dan memberi waktu drain. Setelah budget drain habis, context pekerjaan dibatalkan. Resource ditutup setelah handler selesai. Hashing password adalah pekerjaan CPU yang dibatasi panjang input dan parameter Argon2id.

Lihat [glosarium](../GLOSSARY.md), [schema-first](adr/0002-schema-first.md), [cache-aside](adr/0004-cache-aside.md), dan [histori refresh](adr/0005-session-refresh-history.md).
