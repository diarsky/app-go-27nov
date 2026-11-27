package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func workerConfigPath() (string, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return "", fmt.Errorf("folder AppData Windows tidak ditemukan")
	}
	return filepath.Join(appData, "AppGo27Nov", "worker-config.bin"), nil
}
