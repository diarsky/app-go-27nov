# Aplikasi Go Desktop Sederhana

Aplikasi ini menjalankan web server lokal di `http://localhost:8080` dan
membuka dashboard **Hello, World!** di browser default. Aplikasi menggunakan
halaman server-rendered biasa, bukan SPA: setiap pilihan navigasi memuat halaman
baru dari server. JavaScript hanya digunakan untuk membuka/tutup sidebar.

## Struktur UI

- `web/templates/layout.html`: kerangka halaman
- `web/templates/sidebar.html`: navigasi sidebar
- `web/templates/navbar.html`: navbar
- `web/templates/page.html`: konten halaman
- `web/static/app.css`: tampilan dan layout
- `web/static/app.js`: interaksi buka/tutup sidebar

Template dan aset disertakan ke dalam executable saat build, jadi `app.exe`
bisa dijalankan tanpa folder aset tambahan.

Dokumentasi pengembangan dan catatan perubahan ada di [`doc/`](doc/).
Panduan deploy gateway Cloudflare Worker ada di [`worker/README.md`](worker/README.md).

## Cloudflare Worker

Worker menjadi gateway API cloud yang dipanggil aplikasi melalui HTTPS. Atur
URL dan token di **Pengaturan → Hubungkan ke Worker**. Gunakan secret
`APP_AUTH_TOKEN` yang sudah dipasang pada Worker; token harus 32 karakter hex.
Di Windows, token lokal dienkripsi dengan DPAPI untuk akun pengguna saat ini.
Petunjuk lengkap deploy dan batas keamanan ada di [`worker/README.md`](worker/README.md).

## Jalankan

```sh
go run .
```

Buka `http://localhost:8080` jika browser tidak terbuka otomatis. Tekan
`Ctrl+C` di terminal untuk menghentikan aplikasi.

## Build untuk Windows

Jalankan perintah ini di root proyek:

```sh
GOOS=windows GOARCH=amd64 go build -o app.exe .
```

Jalankan `app.exe` di Windows. Aplikasi akan membuka browser default ke
`http://localhost:8080`. Pastikan port 8080 tidak sedang digunakan.