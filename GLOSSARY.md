# Identitas dan Akses

Konteks ini mencakup identitas pengguna, profil yang terlihat melalui API, dan sesi yang dibentuk saat pengguna login.

## Bahasa domain

**Akun**:
Identitas pengguna yang dapat login. Setiap **Akun** memiliki tepat satu **Profil Pengguna** dengan identitas dan siklus hidup yang sama.

**Email Login**:
Alamat email kanonis yang mengidentifikasi **Akun** saat login. Alamat ini dapat digunakan sebelum kepemilikan kotak masuk diverifikasi.

**Profil Pengguna**:
Representasi **Akun** yang disajikan oleh User API.

**Pemilik Profil**:
**Akun** yang identitasnya sama dengan identitas **Profil Pengguna** yang sedang diakses.

**Admin**:
**Akun** yang memiliki hak untuk menjalankan operasi administratif melalui User API.

**Operator**:
Pihak yang menjalankan provisioning admin untuk instalasi starter kit.

**Sesi**:
Hubungan autentikasi yang terbentuk dari satu login untuk satu **Akun**. Login lain menghasilkan **Sesi** tersendiri, dan rotasi refresh token mempertahankan **Sesi** yang sama.
