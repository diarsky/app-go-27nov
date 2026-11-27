# Aplikasi Go Desktop Sederhana

Aplikasi ini menjalankan web server lokal di `http://localhost:8080` dan
membuka dashboard **Hello, World!** di browser default. Dashboard memiliki
navbar, area konten utama, dan sidebar yang dapat dibuka/tutup. Scroll sidebar
terpisah dari scroll konten utama. Tidak memerlukan dependensi eksternal.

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