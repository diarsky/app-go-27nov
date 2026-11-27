package main

import (
	"html/template"
	"net/http"
	"net/url"
)

func settingsHandler(templates *template.Template) http.HandlerFunc {
	settingsPage := pages[3]
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != settingsPage.Path {
			http.NotFound(w, r)
			return
		}
		switch r.Method {
		case http.MethodGet:
			data := pageData{page: settingsPage}
			config, err := loadWorkerConfig()
			if err != nil {
				data.Error = err.Error()
			} else if config.URL != "" {
				data.WorkerURL = config.URL
				data.WorkerConfigured = true
			}
			w.Header().Set("Cache-Control", "no-store")
			switch r.URL.Query().Get("status") {
			case "saved":
				data.Notice = "Konfigurasi Worker berhasil disimpan."
			case "connected":
				data.Notice = "Koneksi ke Cloudflare Worker berhasil."
			}
			renderPage(w, templates, data)
		case http.MethodPost:
			if !sameOriginRequest(r) {
				http.Error(w, "Permintaan ditolak: origin tidak valid", http.StatusForbidden)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Form tidak valid", http.StatusBadRequest)
				return
			}
			action := r.FormValue("action")
			if action != "save" && action != "test" {
				http.Error(w, "Aksi tidak valid", http.StatusBadRequest)
				return
			}

			config := workerConfig{
				URL:   r.FormValue("worker_url"),
				Token: r.FormValue("worker_token"),
			}
			if config.Token == "" {
				saved, err := loadWorkerConfig()
				if err != nil {
					renderSettingsError(w, templates, settingsPage, err.Error())
					return
				}
				config.Token = saved.Token
			}
			config, err := validateWorkerConfig(config)
			if err != nil {
				renderSettingsError(w, templates, settingsPage, err.Error())
				return
			}
			if err := saveWorkerConfig(config); err != nil {
				renderSettingsError(w, templates, settingsPage, err.Error())
				return
			}

			if action == "test" {
				if err := checkWorker(r.Context(), config); err != nil {
					renderSettingsError(w, templates, settingsPage, "Konfigurasi tersimpan, tetapi uji koneksi gagal: "+err.Error())
					return
				}
				http.Redirect(w, r, "/settings?status=connected", http.StatusSeeOther)
				return
			}
			http.Redirect(w, r, "/settings?status=saved", http.StatusSeeOther)
		default:
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "Metode tidak diizinkan", http.StatusMethodNotAllowed)
		}
	}
}

func renderSettingsError(w http.ResponseWriter, templates *template.Template, settingsPage page, message string) {
	config, err := loadWorkerConfig()
	if err != nil {
		message += " (konfigurasi tersimpan juga tidak dapat dibaca)"
	}
	renderPage(w, templates, pageData{
		page:             settingsPage,
		WorkerURL:        config.URL,
		WorkerConfigured: config.URL != "",
		Error:            message,
	})
}

func sameOriginRequest(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return false
	}
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return parsed.Scheme == "http" && parsed.Host == r.Host && parsed.Path == "" && parsed.RawQuery == "" && parsed.Fragment == ""
}
