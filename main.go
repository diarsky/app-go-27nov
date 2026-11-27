package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
)

const address = "localhost:8080"

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Hello World</title>
</head>
<body>
  <h1>Hello, World!</h1>
</body>
</html>`)
	})

	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("Tidak bisa menjalankan server di http://%s: %v", address, err)
	}

	server := &http.Server{Handler: mux}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.Serve(listener)
	}()

	url := "http://" + address
	fmt.Printf("Aplikasi berjalan di %s\nTekan Ctrl+C untuk berhenti.\n", url)
	if err := openBrowser(url); err != nil {
		log.Printf("Browser tidak bisa dibuka otomatis: %v\nSilakan buka %s secara manual.", err, url)
	}

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	defer signal.Stop(interrupt)

	select {
	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server berhenti: %v", err)
		}
	case <-interrupt:
		if err := server.Shutdown(context.Background()); err != nil {
			log.Fatalf("Gagal menghentikan server: %v", err)
		}
		fmt.Println("Aplikasi dihentikan.")
	}
}

func openBrowser(url string) error {
	var command string
	var args []string

	switch runtime.GOOS {
	case "windows":
		command, args = "rundll32", []string{"url.dll,FileProtocolHandler", url}
	case "darwin":
		command, args = "open", []string{url}
	default:
		command, args = "xdg-open", []string{url}
	}

	process := exec.Command(command, args...)
	if err := process.Start(); err != nil {
		return err
	}
	return process.Process.Release()
}
