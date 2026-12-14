# Contoh data import sekolah

## Contoh 1: format LMS

`contoh-1-format-lms.csv` dapat langsung dicoba pada menu import pengguna.

- Baris pertama adalah nama kolom yang sudah sesuai sistem.
- `role` memakai `Siswa` atau `Guru`.
- Kata sandi hanya contoh untuk pengujian lokal.
- NIS, NISN, ID, dan nomor HP sebaiknya disimpan sebagai teks di Excel agar angka nol di depan tidak hilang.

## Contoh 2: format Excel sekolah

`contoh-2-format-sekolah.csv` mensimulasikan file dari sekolah dan dapat
digunakan untuk mencoba mapping kolom pada menu **Kelas → Import Excel**.
Pilih mode **Anggota kelas yang sudah ada**, lalu petakan Rombel, Tahun
Pelajaran, Kompetensi Keahlian, dan NIS. Nama siswa dan wali kelas di contoh
tidak dipakai oleh import anggota.

| Kolom sekolah | Kolom LMS |
|---|---|
| Rombel | Nama kelas / rombel |
| Tingkat | Tingkat kelas (opsional; membantu membedakan kelas) |
| NIS | NIS siswa |
| Kompetensi Keahlian | Jurusan |
| Tahun Pelajaran | Tahun ajaran |

Urutan operasionalnya: import akun siswa terlebih dahulu (berkas akun wajib
memiliki kolom Peran—isi `Siswa` untuk seluruh siswa—dan kata sandi awal), buat
kelas jika belum ada, lalu import anggota kelas.
Saat membuat kelas, sistem membutuhkan tahun ajaran, jenjang, jurusan, dan
tingkat yang sudah terdaftar. Jika Excel sekolah tidak memiliki kolom jenjang,
pilih jenjang default pada formulir. Jangan menggunakan kata sandi contoh untuk
akun sungguhan.

Import kelas dan anggota dibatasi untuk admin dan diproses atomik: bila ada
baris invalid, tidak ada baris dalam batch yang disimpan. Riwayat mencatat
pengunggah, waktu, nama berkas, serta jumlah berhasil/gagal; isi berkas dan
data pribadi tidak disimpan dalam riwayat. Penugasan wali kelas belum diimpor
karena nama guru saja tidak cukup untuk mengidentifikasi akun secara unik.
