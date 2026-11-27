# Cloudflare Worker Gateway

- Menambahkan proyek Worker terpisah di `worker/` dengan route health,
  autentikasi Bearer token, dan konfigurasi Wrangler.
- Menambahkan pengaturan URL dan token Worker pada aplikasi Go.
- Pada Windows, konfigurasi dilindungi menggunakan DPAPI per akun pengguna.
- Koneksi diuji dari server Go ke `GET /api/health`; browser tidak mengirim
  token langsung ke Worker.
- Worker adalah gateway request keluar, bukan tunnel menuju localhost.
