# Simpan sesi login dan histori rotasi secara terpisah

Setiap login menghasilkan sesi yang tetap sama sepanjang rotasi dan harus bisa dicabut saat refresh token lama dipakai ulang. Simpan sesi dan histori hash refresh token dalam tabel terpisah agar rotasi dan logout dapat mengunci row sesi yang sama dan reuse tetap terdeteksi sampai batas waktu sesi. Desain ini menambah row per rotasi dan memberi satu tempat untuk mencabut sesi secara atomik. [RFC 9700 §4.14.2](https://www.rfc-editor.org/rfc/rfc9700.html#section-4.14.2)
