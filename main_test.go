package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPageRoutesRenderServerPages(t *testing.T) {
	handler, err := newHandler()
	if err != nil {
		t.Fatal(err)
	}

	for _, currentPage := range pages {
		t.Run(currentPage.Path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, currentPage.Path, nil)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}
			expectedHeading := currentPage.Heading
			if currentPage.Key == "settings" {
				expectedHeading = "Hubungkan ke Worker"
			}
			if !strings.Contains(response.Body.String(), "<h1>"+expectedHeading+"</h1>") {
				t.Fatalf("response does not contain page heading %q", expectedHeading)
			}
			if !strings.Contains(response.Body.String(), `aria-current="page"`) {
				t.Fatal("response does not mark the active navigation link")
			}
		})
	}
}

func TestHandlerServesAssetsAndRejectsUnknownRoutes(t *testing.T) {
	handler, err := newHandler()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		path       string
		statusCode int
		contains   string
	}{
		{path: "/static/app.css", statusCode: http.StatusOK, contains: ".sidebar"},
		{path: "/unknown", statusCode: http.StatusNotFound},
	}
	for _, test := range tests {
		request := httptest.NewRequest(http.MethodGet, test.path, nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		if response.Code != test.statusCode {
			t.Errorf("%s: status = %d, want %d", test.path, response.Code, test.statusCode)
		}
		if test.contains != "" && !strings.Contains(response.Body.String(), test.contains) {
			t.Errorf("%s: response does not contain %q", test.path, test.contains)
		}
	}
}

func TestPageRoutesAllowOnlyGet(t *testing.T) {
	handler, err := newHandler()
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
	if response.Header().Get("Allow") != http.MethodGet {
		t.Fatalf("Allow = %q, want %q", response.Header().Get("Allow"), http.MethodGet)
	}
}

func TestWorkerConfigValidation(t *testing.T) {
	valid := workerConfig{
		URL:   "https://gateway.example.workers.dev/",
		Token: "0123456789abcdef0123456789abcdef",
	}
	config, err := validateWorkerConfig(valid)
	if err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	if config.URL != "https://gateway.example.workers.dev" {
		t.Fatalf("normalized URL = %q", config.URL)
	}

	invalidConfigs := []workerConfig{
		{URL: "http://gateway.example.workers.dev", Token: valid.Token},
		{URL: "https://gateway.example.workers.dev/path", Token: valid.Token},
		{URL: valid.URL, Token: "not-a-secret"},
	}
	for _, invalid := range invalidConfigs {
		if _, err := validateWorkerConfig(invalid); err == nil {
			t.Errorf("validateWorkerConfig(%+v) succeeded, want error", invalid)
		}
	}
}

func TestWorkerConfigStoreRoundTrip(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("APPDATA", configDir)
	config := workerConfig{
		URL:   "https://gateway.example.workers.dev",
		Token: "0123456789abcdef0123456789abcdef",
	}

	if err := saveWorkerConfig(config); err != nil {
		t.Fatal(err)
	}
	got, err := loadWorkerConfig()
	if err != nil {
		t.Fatal(err)
	}
	if got != config {
		t.Fatalf("loaded config = %+v, want %+v", got, config)
	}

	path, err := workerConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Dir(path)); err != nil {
		t.Fatalf("config folder was not created: %v", err)
	}
}

func TestWorkerHealthCheckSendsBearerToken(t *testing.T) {
	token := "0123456789abcdef0123456789abcdef"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/health" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+token {
			t.Errorf("Authorization = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer server.Close()

	config := workerConfig{URL: server.URL, Token: token}
	if err := checkWorker(context.Background(), config); err != nil {
		t.Fatalf("checkWorker failed: %v", err)
	}
}

func TestSettingsPostRequiresSameOrigin(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("APPDATA", configDir)
	handler, err := newHandler()
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/settings", strings.NewReader(
		"worker_url=https%3A%2F%2Fgateway.example.workers.dev&worker_token=0123456789abcdef0123456789abcdef",
	))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "app-go-27nov", "worker-config.bin")); !os.IsNotExist(err) {
		t.Fatalf("configuration was unexpectedly written: %v", err)
	}
}

func TestSettingsCanSaveWorkerConfigWithoutRenderingToken(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("APPDATA", configDir)
	handler, err := newHandler()
	if err != nil {
		t.Fatal(err)
	}

	token := "0123456789abcdef0123456789abcdef"
	form := url.Values{
		"worker_url":   {"https://gateway.example.workers.dev"},
		"worker_token": {token},
		"action":       {"save"},
	}
	request := httptest.NewRequest(http.MethodPost, "/settings", strings.NewReader(form.Encode()))
	request.Host = "localhost:8080"
	request.Header.Set("Origin", "http://localhost:8080")
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusSeeOther, response.Body.String())
	}

	request = httptest.NewRequest(http.MethodGet, "/settings", nil)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if strings.Contains(response.Body.String(), token) {
		t.Fatal("settings page rendered the saved auth token")
	}
}

func TestWorkerConfigFileIsNotJSONWrapper(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("APPDATA", configDir)
	config := workerConfig{
		URL:   "https://gateway.example.workers.dev",
		Token: "0123456789abcdef0123456789abcdef",
	}
	if err := saveWorkerConfig(config); err != nil {
		t.Fatal(err)
	}
	path, err := workerConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var decoded workerConfig
	if runtime.GOOS == "windows" && json.Unmarshal(data, &decoded) == nil && decoded.Token == config.Token {
		t.Fatal("configuration file contains the token as plain JSON")
	}
}
