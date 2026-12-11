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
