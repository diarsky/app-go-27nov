//go:build !windows

package main

import (
	"os"
	"path/filepath"
)

func workerConfigPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "app-go-27nov", "worker-config.bin"), nil
}
