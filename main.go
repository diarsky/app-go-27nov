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
<html lang="id">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Hello World - Dashboard</title>
  <style>
    :root {
      color-scheme: light;
      font-family: Inter, "Segoe UI", Arial, sans-serif;
      color: #172033;
      background: #f4f6fb;
    }

    * { box-sizing: border-box; }

    body {
      margin: 0;
      min-width: 320px;
      height: 100vh;
      overflow: hidden;
    }

    .app {
      display: flex;
      width: 100%;
      height: 100vh;
    }

    .sidebar {
      display: flex;
      flex: 0 0 260px;
      flex-direction: column;
      overflow: hidden;
      background: #172033;
      color: #d3d9e7;
      transition: flex-basis 180ms ease;
    }

    .sidebar.closed { flex-basis: 0; }

    .sidebar-inner {
      display: flex;
      flex: 0 0 260px;
      flex-direction: column;
      width: 260px;
      height: 100%;
    }

    .brand {
      display: flex;
      align-items: center;
      gap: 12px;
      min-height: 72px;
      padding: 0 22px;
      border-bottom: 1px solid #2b3549;
      color: #fff;
      font-size: 17px;
      font-weight: 700;
    }

    .brand-mark {
      display: grid;
      width: 32px;
      height: 32px;
      place-items: center;
      border-radius: 10px;
      background: #6d7cff;
      color: #fff;
    }

    .nav-scroll {
      flex: 1;
      overflow-y: auto;
      padding: 20px 14px;
      scrollbar-color: #46516a #172033;
      scrollbar-width: thin;
    }

    .nav-label {
      margin: 4px 10px 10px;
      color: #8994aa;
      font-size: 11px;
      font-weight: 700;
      letter-spacing: 1px;
      text-transform: uppercase;
    }

    .nav-link {
      display: flex;
      align-items: center;
      gap: 12px;
      min-height: 44px;
      margin: 4px 0;
      padding: 0 12px;
      border-radius: 9px;
      color: #c4ccda;
      font-size: 14px;
      text-decoration: none;
    }

    .nav-link:hover, .nav-link.active {
      background: #29344b;
      color: #fff;
    }

    .nav-icon {
      width: 20px;
      color: #9eabff;
      text-align: center;
    }

    .sidebar-footer {
      padding: 16px 22px;
      border-top: 1px solid #2b3549;
      color: #8994aa;
      font-size: 12px;
    }

    .workspace {
      display: flex;
      flex: 1;
      min-width: 0;
      flex-direction: column;
    }

    .topbar {
      display: flex;
      flex: 0 0 72px;
      align-items: center;
      gap: 16px;
      padding: 0 28px;
      border-bottom: 1px solid #e7eaf1;
      background: #fff;
    }

    .toggle {
      display: grid;
      width: 40px;
      height: 40px;
      place-items: center;
      border: 1px solid #e3e7ef;
      border-radius: 10px;
      background: #fff;
      color: #39445a;
      cursor: pointer;
      font-size: 19px;
    }

    .toggle:hover { background: #f4f6fb; }
    .topbar-title { font-size: 15px; font-weight: 600; }
    .topbar-spacer { flex: 1; }
    .status { color: #647087; font-size: 13px; }

    .main-scroll {
      flex: 1;
      overflow: auto;
      padding: 36px;
    }

    .welcome-card {
      max-width: 900px;
      min-height: 260px;
      padding: 36px;
      border: 1px solid #e8ebf2;
      border-radius: 16px;
      background: #fff;
      box-shadow: 0 8px 26px rgb(30 45 80 / 5%);
    }

    .eyebrow {
      margin: 0 0 12px;
      color: #6474ed;
      font-size: 12px;
      font-weight: 700;
      letter-spacing: 1px;
      text-transform: uppercase;
    }

    h1 { margin: 0 0 12px; font-size: clamp(28px, 4vw, 40px); }
    .welcome-card p:last-child { margin: 0; color: #68748a; line-height: 1.7; }

    @media (max-width: 600px) {
      .topbar { padding: 0 16px; }
      .main-scroll { padding: 20px 16px; }
      .welcome-card { padding: 26px 22px; }
      .status { display: none; }
    }

    @media (prefers-reduced-motion: reduce) {
      .sidebar { transition: none; }
    }
  </style>
</head>
<body>
  <div class="app">
    <aside class="sidebar" id="sidebar">
      <div class="sidebar-inner">
        <div class="brand"><span class="brand-mark">A</span><span>Aplikasi Saya</span></div>
        <nav class="nav-scroll" aria-label="Navigasi utama">
          <p class="nav-label">Menu</p>
          <a class="nav-link active" href="#"><span class="nav-icon">⌂</span>Dashboard</a>
          <a class="nav-link" href="#"><span class="nav-icon">▦</span>Proyek</a>
          <a class="nav-link" href="#"><span class="nav-icon">◷</span>Aktivitas</a>
          <a class="nav-link" href="#"><span class="nav-icon">⚙</span>Pengaturan</a>
          <p class="nav-label">Lainnya</p>
          <a class="nav-link" href="#"><span class="nav-icon">?</span>Bantuan</a>
        </nav>
        <div class="sidebar-footer">Aplikasi lokal · v1.0</div>
      </div>
    </aside>
    <div class="workspace">
      <header class="topbar">
        <button class="toggle" id="sidebar-toggle" type="button" aria-label="Tutup sidebar" aria-controls="sidebar" aria-expanded="true">☰</button>
        <div class="topbar-title">Dashboard</div>
        <div class="topbar-spacer"></div>
        <div class="status">Berjalan di localhost:8080</div>
      </header>
      <main class="main-scroll">
        <section class="welcome-card">
          <p class="eyebrow">Dashboard</p>
          <h1>Hello, World!</h1>
          <p>Selamat datang di aplikasi desktop sederhana Anda. Gunakan menu di sidebar untuk navigasi.</p>
        </section>
      </main>
    </div>
  </div>
  <script>
    const sidebar = document.getElementById("sidebar");
    const toggle = document.getElementById("sidebar-toggle");

    toggle.addEventListener("click", () => {
      const isOpen = toggle.getAttribute("aria-expanded") === "true";
      sidebar.classList.toggle("closed", isOpen);
      toggle.setAttribute("aria-expanded", String(!isOpen));
      toggle.setAttribute("aria-label", isOpen ? "Buka sidebar" : "Tutup sidebar");
    });
  </script>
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
