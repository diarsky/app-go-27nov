# Cloudflare Worker Gateway

Worker ini menjadi satu pintu API cloud untuk aplikasi Go. Saat ini tersedia
endpoint health terautentikasi; integrasi layanan lain dapat ditambahkan di
`src/routes/` tanpa mengubah proses koneksi dari aplikasi desktop.

Worker adalah endpoint cloud yang menerima request keluar dari aplikasi. Worker
tidak membuat koneksi masuk ke `localhost:8080` dan bukan tunnel untuk membuka
server lokal ke internet.
Koneksi saat ini berupa request HTTPS saat pengguna memilih **Simpan & uji
koneksi**, bukan koneksi persisten yang terus terbuka.

## Struktur

- `src/index.ts`: routing HTTP.
- `src/auth.ts`: validasi Bearer token.
- `src/routes/health.ts`: endpoint pemeriksaan koneksi.
- `src/types.ts`: tipe binding secret.
- `wrangler.toml`: konfigurasi deploy.

## Deploy

1. Pasang Node.js LTS dan jalankan dari folder ini:

   ```sh
   npm install
   npx wrangler login
   ```

2. Buat token acak 32 karakter heksadesimal. Contoh dengan OpenSSL:

   ```sh
   openssl rand -hex 16
   ```

   Jangan masukkan token ke source code, `wrangler.toml`, atau Git.

3. Simpan token sebagai secret Worker. Wrangler akan meminta nilainya secara
   interaktif:

   ```sh
   npx wrangler secret put APP_AUTH_TOKEN
   ```

   Tempel token yang dibuat tadi pada prompt Wrangler.

4. Deploy:

   ```sh
   npm run deploy
   ```

5. Salin URL Worker yang diberikan Cloudflare, biasanya
   `https://app-go-27nov-gateway.<akun>.workers.dev`. Di aplikasi desktop buka
   **Pengaturan → Hubungkan ke Worker**, tempel URL dan token yang sama, lalu
   pilih **Simpan & uji koneksi**.

Secret tersimpan pada environment Worker melalui Cloudflare Secrets dan tidak
ada nilainya di repo. Setelah rotasi secret dengan `wrangler secret put`, token
di pengaturan aplikasi juga harus diperbarui.

## Pengembangan lokal

Salin `.dev.vars.example` menjadi `.dev.vars`, lalu ganti placeholder dengan
token 32 karakter hex lokal. File `.dev.vars` diabaikan Git.

```sh
npm run dev
```

Jalankan `npm run typecheck` untuk pemeriksaan tipe. Jangan deploy token lokal.

## API

- `GET /api/health`: butuh header `Authorization: Bearer <32-hex-token>`.
- Token salah/tidak ada menghasilkan `401`; route tidak dikenal menghasilkan
  `404`.
- Tidak ada CORS karena request dikirim server Go, bukan JavaScript browser.

## Keamanan token lokal

Di Windows, aplikasi melindungi file konfigurasi dengan Windows DPAPI untuk
akun Windows yang sedang digunakan. Ini mencegah token tersimpan sebagai teks
biasa, tetapi bukan perlindungan terhadap malware atau proses yang sudah
berjalan sebagai pengguna yang sama. Pada sistem non-Windows, file konfigurasi
hanya dibatasi permission akun pengguna dan tidak dienkripsi. Jangan
membagikan token dan rotasikan secret jika token terekspos.
