package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func main() {
	var (
		origin      string
		destination string
		date        string
		routeType   string
		waitSec     int
	)

	flag.StringVar(&origin, "from", "2900700", "Origin city train station code (default: 2900700)")
	flag.StringVar(&destination, "to", "2900000", "Destination city train station code (default: 2900000)")

	flag.StringVar(&date, "d", "2026-12-22", "Departure date in YYYY-MM-DD format (default: 2026-12-22)")
	flag.StringVar(&date, "date", "2026-12-22", "Departure date in YYYY-MM-DD format (default: 2026-12-22)")

	flag.StringVar(&routeType, "t", "INTERCITY", "Train route direction (default: INTERCITY)")
	flag.StringVar(&routeType, "type", "INTERCITY", "Train route direction (default: INTERCITY)")

	flag.IntVar(&waitSec, "w", 5, "Seconds to wait between getting the CSRF token and making a POST request (default: 5)")
	flag.IntVar(&waitSec, "wait", 5, "Seconds to wait between getting the CSRF token and making a POST request (default: 5)")

	flag.Parse()

	payload := Payload{
		Directions: Directions{
			Forward: Direction{
				Date:           date,
				DepStationCode: origin,
				ArvStationCode: destination,
			},
		},
		RouteType: routeType,
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	fmt.Println("[-] Loading the saved CSRF token if exists...")
	csrfToken, err := loadCSRFToken("session/csrf.json")
	if err != nil {
		fmt.Println("[-] Saved CSRF token doesn't exist, issuing new CSRF token...")
		csrfToken, err = getCSRFToken(client)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[!] Failed to get CSRF token: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("[-] Waiting %d seconds to not to trigger anything...\n", waitSec)
		time.Sleep(time.Duration(waitSec) * time.Second)
	}

	now := time.Now().Format("2006-01-02T15:04:05.000000")
	if err := getData(client, csrfToken, payload, now, 0); err != nil {
		fmt.Fprintf(os.Stderr, "[!] %v\n", err)
		os.Exit(1)
	}
}

func loadCSRFToken(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	var cookies map[string]string
	if err := json.Unmarshal(data, &cookies); err != nil {
		return "", err
	}

	token, ok := cookies["XSRF-TOKEN"]
	if !ok || token == "" {
		return "", fmt.Errorf("XSRF-TOKEN not found in %s", path)
	}
	return token, nil
}

func getData(client *http.Client, csrfToken string, payload Payload, timestamp string, attempt int) error {
	if attempt > 1 {
		return fmt.Errorf("failed to establish communication with the backend api, can't be helped")
	}

	fmt.Println("[-] Making a post request to the backend api...")
	statusCode, body, err := fetchData(client, csrfToken, payload)
	if err != nil {
		return fmt.Errorf("request error: %w", err)
	}

	fmt.Println("[-] Status code:", statusCode)

	switch statusCode {
	case http.StatusOK:
		if err := os.MkdirAll("data", 0755); err != nil {
			return fmt.Errorf("failed to create data directory: %w", err)
		}

		var parsed any
		if err := json.Unmarshal(body, &parsed); err != nil {
			return fmt.Errorf("failed to parse response JSON: %w", err)
		}
		pretty, err := json.MarshalIndent(parsed, "", "    ")
		if err != nil {
			return fmt.Errorf("failed to format response JSON: %w", err)
		}

		outPath := filepath.Join("data", fmt.Sprintf("search_res_%s.json", timestamp))
		if err := os.WriteFile(outPath, pretty, 0644); err != nil {
			return fmt.Errorf("failed to write output file: %w", err)
		}
		fmt.Printf("[+] Saved: %s\n", outPath)
		return nil

	case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, 419:
		fmt.Println("[!] Possible CSRF token expiration. Issuing new CSRF token...")
		newToken, err := getCSRFToken(client)
		if err != nil {
			return fmt.Errorf("failed to refresh CSRF token: %w", err)
		}
		fmt.Println("[-] Re-trying to get the data...")
		return getData(client, newToken, payload, timestamp, attempt+1)

	default:
		return fmt.Errorf("failed to establish communication with the backend api, can't be helped (status %d)", statusCode)
	}
}
