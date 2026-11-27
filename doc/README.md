# Dokumentasi Proyek

Dokumentasi ini menjadi titik awal untuk mengembangkan atau mem-fork aplikasi.

## Struktur

- `../main.go`: server HTTP, daftar halaman, dan routing.
- `../main_test.go`: pengujian route dan aset.
- `../web/templates/`: template HTML server-rendered.
- `../web/static/`: CSS dan JavaScript.
- `../worker/`: proyek Cloudflare Worker gateway dan petunjuk deploy.
- `log/`: catatan perubahan pengembangan.

## Menambah Halaman

1. Tambahkan data halaman (path, key, judul, heading, deskripsi) pada daftar
   `pages` di `main.go`.
2. Tambahkan tautan untuk halaman tersebut pada `web/templates/sidebar.html`.
3. Tambahkan atau sesuaikan pengujian route di `main_test.go`.
4. Jalankan `go test ./...`, lalu build ulang executable Windows sesuai
   petunjuk di README utama.

Template dan aset di dalam `web/` di-embed saat build. Tidak perlu menyalin
folder aset ke samping executable.

## Fork

Untuk fork, perbarui nama aplikasi, route, dan konten UI sesuai kebutuhan.
Perubahan penting dan keputusan pengembangan dapat dicatat di `log/`.

## Cloudflare Worker

Worker menerima request API keluar dari aplikasi Go sebagai satu gateway.
Worker tidak dapat membuka koneksi masuk ke server `localhost`; gunakan
Cloudflare Tunnel jika suatu saat memang perlu mengekspos server lokal.
Ikuti [`../worker/README.md`](../worker/README.md) untuk mengatur secret dan
deploy.
