package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Direction struct {
	Date           string `json:"date" example:"2026-12-22"`
	DepStationCode string `json:"depStationCode" example:"2900700"`
	ArvStationCode string `json:"arvStationCode" example:"2900000"`
}

type Directions struct {
	Forward Direction `json:"forward"`
}

type Payload struct {
	Directions Directions `json:"directions"`
	RouteType  string     `json:"routeType" example:"INTERCITY"`
}

func fetchData(client *http.Client, csrfToken string, payload Payload) (int, []byte, error) {
	const url = "https://eticket.uzrailpass.uz/api/v3/handbook/trains/list"

	body, err := json.Marshal(payload)
	if err != nil {
		return 0, nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/156.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Language", "uz")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("device-type", "BROWSER")
	req.Header.Set("Referer", "https://eticket.uzrailpass.uz/uz/pages/trains-page")
	req.Header.Set("Origin", "https://eticket.uzrailpass.uz")
	req.Header.Set("Cookie", fmt.Sprintf("XSRF-TOKEN=%s", csrfToken))
	req.Header.Set("x-xsrf-token", csrfToken)

	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("POST %s failed: %w", url, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return resp.StatusCode, respBody, nil
}
