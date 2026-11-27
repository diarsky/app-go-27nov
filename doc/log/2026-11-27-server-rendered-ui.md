# UI Server-Rendered

- Memisahkan layout, sidebar, navbar, CSS, dan JavaScript ke folder `web/`.
- Menggunakan halaman server-rendered dengan route terpisah, bukan SPA.
- Meng-embed template dan aset ke executable Windows.
- Verifikasi: `go test ./...` dan build `GOOS=windows GOARCH=amd64`.
