package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestHealthEndpoint(t *testing.T) {
	srv := &Server{
		httpClient:   &http.Client{},
		tokenManager: &TokenManager{token: "test-token"},
	}
	app := setupApp(srv)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestSearchTrainsValidation(t *testing.T) {
	srv := &Server{
		httpClient:   &http.Client{},
		tokenManager: &TokenManager{token: "test-token"},
	}
	app := setupApp(srv)

	req := httptest.NewRequest(http.MethodPost, "/api/trains/search", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing fields, got %d", resp.StatusCode)
	}
}

func TestSearchTrainsSuccess(t *testing.T) {
	mockClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(`{"trains":[{"number":"760F"}]}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}

	srv := &Server{
		httpClient:   mockClient,
		tokenManager: &TokenManager{token: "test-token", client: mockClient},
	}
	app := setupApp(srv)

	payload := Payload{
		Directions: Directions{
			Forward: Direction{
				Date:           "2026-12-22",
				DepStationCode: "2900700",
				ArvStationCode: "2900000",
			},
		},
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/trains/search", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}
