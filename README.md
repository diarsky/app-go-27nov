# Aplikasi Go Desktop Sederhana

Aplikasi ini menjalankan web server lokal di `http://localhost:8080` dan
membuka halaman **Hello, World!** di browser default. Tidak memerlukan
dependensi eksternal.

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