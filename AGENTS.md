# Panduan AI untuk repo LMS

Instruksi ini berlaku untuk Codex dan Antigravity.

## Konteks

- Repo berisi API Go di `backend/` dan aplikasi Next.js di `frontend/`.
- Panduan repo merencanakan dua Vercel Project dan TiDB Cloud; jangan menganggap deployment atau migrasi sudah berhasil tanpa bukti dashboard.
- Frontend memakai `BACKEND_URL` server-side. Backend memakai variabel `DB_*`, `DB_TLS`, `AUTH_JWT_SECRET`, dan `PORT`.
- Unggahan backend masih memakai disk lokal, yang tidak persisten di Vercel.

## Batas aman

- Kerjakan hanya permintaan yang diberikan; baca panduan dan kode terkait dulu, lalu buat perubahan sekecil mungkin.
- Jangan membaca, menyalin, menampilkan, atau meng-commit nilai rahasia dari `.env`. Gunakan `.env.example` sebagai referensi.
- Jangan deploy, push, mengubah kredensial, menjalankan migrasi ke database remote/production, menghapus data, atau menjalankan operasi destruktif tanpa izin eksplisit untuk target tersebut.
- Untuk perubahan database atau deployment, jelaskan dampak dan langkah aman terlebih dahulu; jangan menganggap rencana di README sebagai izin menjalankannya.
- Jalankan pemeriksaan terkecil yang relevan setelah perubahan. Laporkan berkas yang diubah, pemeriksaan yang dijalankan, dan hal yang belum dapat diverifikasi. Jangan mengklaim deploy atau perubahan data berhasil tanpa bukti.
