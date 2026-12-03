package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

func getCSRFToken(client *http.Client) (string, error) {
	const url = "https://eticket.uzrailpass.uz/api/v1/csrf-token"

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/156.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Language", "uz")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("device-type", "BROWSER")
	req.Header.Set("Referer", "https://eticket.uzrailpass.uz/uz/pages/trains-page")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("GET %s failed: %w", url, err)
	}
	defer resp.Body.Close()

	cookies := make(map[string]string)
	for _, c := range resp.Cookies() {
		if c.Value != "" {
			cookies[c.Name] = c.Value
		}
	}

	fmt.Printf("[+] Received new CSRF token: %v\n", cookies)

	if err := os.MkdirAll("session", 0755); err != nil {
		return "", fmt.Errorf("failed to create session directory: %w", err)
	}

	data, err := json.MarshalIndent(cookies, "", "    ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal cookies: %w", err)
	}

	if err := os.WriteFile(filepath.Join("session", "csrf.json"), data, 0644); err != nil {
		return "", fmt.Errorf("failed to save csrf.json: %w", err)
	}

	token, ok := cookies["XSRF-TOKEN"]
	if !ok || token == "" {
		return "", fmt.Errorf("XSRF-TOKEN cookie not present in response")
	}

	return token, nil
}
