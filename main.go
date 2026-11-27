package main

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
)

const address = "localhost:8080"

//go:embed web/templates/*.html web/static/*
var webFiles embed.FS

type page struct {
	Path        string
	Key         string
	Title       string
	Heading     string
	Description string
}

type pageData struct {
	page
	WorkerURL        string
	WorkerConfigured bool
	Notice           string
	Error            string
}

var pages = []page{
	{
		Path:        "/",
		Key:         "dashboard",
		Title:       "Dashboard",
		Heading:     "Hello, World!",
		Description: "Selamat datang di aplikasi desktop sederhana Anda. Gunakan menu di sidebar untuk navigasi.",
	},
	{
		Path:        "/projects",
		Key:         "projects",
		Title:       "Proyek",
		Heading:     "Proyek",
		Description: "Halaman proyek. Konten fitur ini dapat dikembangkan secara terpisah.",
	},
	{
		Path:        "/activity",
		Key:         "activity",
		Title:       "Aktivitas",
		Heading:     "Aktivitas",
		Description: "Halaman aktivitas. Konten fitur ini dapat dikembangkan secara terpisah.",
	},
	{
		Path:        "/settings",
		Key:         "settings",
		Title:       "Pengaturan",
		Heading:     "Pengaturan",
		Description: "Halaman pengaturan. Konten fitur ini dapat dikembangkan secara terpisah.",
	},
	{
		Path:        "/help",
		Key:         "help",
		Title:       "Bantuan",
		Heading:     "Bantuan",
		Description: "Halaman bantuan. Konten fitur ini dapat dikembangkan secara terpisah.",
	},
}

func newHandler() (http.Handler, error) {
	templates, err := template.ParseFS(webFiles, "web/templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("gagal memuat template: %w", err)
	}

	staticFiles, err := fs.Sub(webFiles, "web/static")
	if err != nil {
		return nil, fmt.Errorf("gagal memuat aset statis: %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFiles))))
	for _, currentPage := range pages {
		currentPage := currentPage
		if currentPage.Key == "settings" {
			mux.HandleFunc(currentPage.Path, settingsHandler(templates))
			continue
		}
		mux.HandleFunc(currentPage.Path, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != currentPage.Path {
				http.NotFound(w, r)
				return
			}
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", http.MethodGet)
				http.Error(w, "Metode tidak diizinkan", http.StatusMethodNotAllowed)
				return
			}

			renderPage(w, templates, pageData{page: currentPage})
		})
	}

	return mux, nil
}

func renderPage(w http.ResponseWriter, templates *template.Template, data pageData) {
	var body bytes.Buffer
	if err := templates.ExecuteTemplate(&body, "layout", data); err != nil {
		log.Printf("Gagal merender halaman %q: %v", data.Path, err)
		http.Error(w, "Gagal menampilkan halaman", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = body.WriteTo(w)
}

func main() {
	handler, err := newHandler()
	if err != nil {
		log.Fatalf("Tidak bisa menyiapkan aplikasi: %v", err)
	}

	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("Tidak bisa menjalankan server di http://%s: %v", address, err)
	}

	server := &http.Server{Handler: handler}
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
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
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
