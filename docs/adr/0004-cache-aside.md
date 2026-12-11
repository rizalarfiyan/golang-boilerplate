# Cache-aside untuk pembacaan profil oleh pemilik

Penghapusan akun harus langsung berlaku pada otorisasi dan pembacaan profil, sedangkan invalidasi Redis dapat gagal setelah transaksi PostgreSQL berhasil. Cache-aside hanya melayani `GET /users/{id}` oleh pemilik setelah keberadaan akun diperiksa di PostgreSQL. Batas ini mengurangi cakupan cache, menjaga pembacaan administratif dan `/auth/me` tetap terkini, serta menerima kemungkinan nilai nama lama sampai TTL berakhir jika invalidasi gagal.
