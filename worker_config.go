package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type workerConfig struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

var workerTokenPattern = regexp.MustCompile(`^[a-fA-F0-9]{32}$`)

func validateWorkerConfig(config workerConfig) (workerConfig, error) {
	config.URL = strings.TrimRight(strings.TrimSpace(config.URL), "/")
	config.Token = strings.TrimSpace(config.Token)

	parsed, err := url.Parse(config.URL)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" ||
		parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Path != "" {
		return workerConfig{}, errors.New("URL Worker harus berupa alamat HTTPS dasar, contoh: https://nama-worker.workers.dev")
	}
	if !workerTokenPattern.MatchString(config.Token) {
		return workerConfig{}, errors.New("kode auth harus tepat 32 karakter heksadesimal")
	}
	return config, nil
}

func loadWorkerConfig() (workerConfig, error) {
	path, err := workerConfigPath()
	if err != nil {
		return workerConfig{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return workerConfig{}, nil
	}
	if err != nil {
		return workerConfig{}, fmt.Errorf("gagal membaca konfigurasi Worker: %w", err)
	}

	plain, err := unprotectConfig(data)
	if err != nil {
		return workerConfig{}, fmt.Errorf("gagal membuka konfigurasi Worker: %w", err)
	}

	var config workerConfig
	if err := json.Unmarshal(plain, &config); err != nil {
		return workerConfig{}, fmt.Errorf("format konfigurasi Worker tidak valid: %w", err)
	}
	if config.URL == "" || config.Token == "" {
		return workerConfig{}, errors.New("konfigurasi Worker tidak lengkap")
	}
	return validateWorkerConfig(config)
}

func saveWorkerConfig(config workerConfig) error {
	config, err := validateWorkerConfig(config)
	if err != nil {
		return err
	}
	path, err := workerConfigPath()
	if err != nil {
		return err
	}
	plain, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("gagal menyiapkan konfigurasi Worker: %w", err)
	}
	protected, err := protectConfig(plain)
	if err != nil {
		return fmt.Errorf("gagal melindungi konfigurasi Worker: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("gagal membuat folder konfigurasi: %w", err)
	}
	tempPath := path + ".tmp"
	if err := os.WriteFile(tempPath, protected, 0600); err != nil {
		return fmt.Errorf("gagal menyimpan konfigurasi Worker: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("gagal memasang konfigurasi Worker: %w", err)
	}
	return nil
}
