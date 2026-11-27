package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func checkWorker(ctx context.Context, config workerConfig) error {
	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, config.URL+"/api/health", nil)
	if err != nil {
		return fmt.Errorf("URL Worker tidak valid: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+config.Token)

	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("gagal menghubungi Worker: %w", err)
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Worker menolak atau gagal merespons (HTTP %d)", response.StatusCode)
	}
	if !strings.HasPrefix(response.Header.Get("Content-Type"), "application/json") {
		return fmt.Errorf("respons Worker bukan JSON")
	}
	return nil
}
