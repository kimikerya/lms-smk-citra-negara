# LMS SMK Citra Negara

Monorepo aplikasi LMS dengan backend Go dan frontend Next.js.

## Struktur

- `backend/` — API Go, migrasi MySQL, dan perintah terkait.
- `frontend/` — aplikasi web Next.js.

## Menjalankan secara lokal

Siapkan MySQL dan konfigurasi `.env` backend berdasarkan `backend/.env.example`.
Ikuti petunjuk instalasi di [README backend](backend/README.md), lalu jalankan
frontend sesuai [README frontend](frontend/README.md).

File environment lokal dan data di `.local/` tidak disimpan di Git.

## Deploy ke Vercel + TiDB Cloud

Hubungkan repo ini sebagai dua Vercel Project: `frontend/` dengan framework
Next.js, dan `backend/` dengan Go runtime (saat ini Beta). Root Directory
masing-masing harus menunjuk ke folder tersebut.

Atur environment backend dari detail koneksi TiDB Cloud: `DB_HOST`, `DB_PORT`,
`DB_USER`, `DB_PASSWORD`, `DB_NAME`, dan `DB_TLS=true`. Tambahkan
`AUTH_JWT_SECRET` acak minimal 32 byte. Vercel menyediakan `PORT`; backend
menggunakannya otomatis. Untuk frontend, set `BACKEND_URL` ke URL publik
Project backend (origin saja, tanpa path tambahan). Jangan memakai
`NEXT_PUBLIC_` untuk URL backend atau secret.

Jalankan migrasi database satu kali sebelum menerima trafik dengan konfigurasi
database yang sama, melalui `go run ./cmd/migrate` dari folder `backend/`.

**Lampiran belum persisten di Vercel:** backend saat ini menyimpan file ke disk
lokal `.local/uploads`, yang dapat hilang saat instance berubah. Siapkan object
storage persisten sebelum mengaktifkan upload di production. Batas upload
aplikasi saat ini 10 MB per file dan 25 MB total; periksa juga batas request
Vercel untuk jalur upload yang digunakan.
