package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	_ "uzrail-api/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"
)

type TokenManager struct {
	mu     sync.RWMutex
	token  string
	client *http.Client
}

func NewTokenManager(client *http.Client) (*TokenManager, error) {
	tm := &TokenManager{client: client}

	token, err := loadCSRFToken("session/csrf.json")
	if err != nil {
		log.Println("[-] Saved CSRF token doesn't exist, issuing new CSRF token...")
		token, err = getCSRFToken(client)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize CSRF token: %w", err)
		}
	}

	tm.token = token
	return tm, nil
}

func (tm *TokenManager) Get() string {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.token
}

func (tm *TokenManager) RefreshIfStale(failedToken string) (string, error) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if tm.token != "" && tm.token != failedToken {
		return tm.token, nil
	}

	newToken, err := getCSRFToken(tm.client)
	if err != nil {
		return "", err
	}
	tm.token = newToken
	return tm.token, nil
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

type Server struct {
	httpClient   *http.Client
	tokenManager *TokenManager
}

func setupApp(srv *Server) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName: "UzRailpass Proxy API",
	})

	app.Use(recover.New())
	app.Use(logger.New())

	app.Get("/swagger/*", swagger.HandlerDefault)
	app.Get("/health", srv.healthCheck)
	app.Post("/api/trains/search", srv.searchTrains)

	return app
}

// healthCheck godoc
// @Summary      Health check
// @Description  Returns service health status
// @Tags         system
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /health [get]
func (s *Server) healthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok"})
}

// searchTrains godoc
// @Summary      Search available trains
// @Description  Proxies train search requests to UzRailpass with automatic CSRF token management
// @Tags         trains
// @Accept       json
// @Produce      json
// @Param        payload  body      Payload  true  "Train search payload"
// @Success      200      {object}  map[string]any
// @Failure      400      {object}  map[string]string
// @Failure      502      {object}  map[string]string
// @Router       /api/trains/search [post]
func (s *Server) searchTrains(c *fiber.Ctx) error {
	var payload Payload
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid JSON payload",
		})
	}

	fwd := payload.Directions.Forward
	if fwd.Date == "" || fwd.DepStationCode == "" || fwd.ArvStationCode == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "directions.forward.date, depStationCode, and arvStationCode are required",
		})
	}
	if payload.RouteType == "" {
		payload.RouteType = "INTERCITY"
	}

	csrfToken := s.tokenManager.Get()
	statusCode, body, err := fetchData(s.httpClient, csrfToken, payload)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error": fmt.Sprintf("upstream request failed: %v", err),
		})
	}

	// Refresh CSRF token once if expired/rejected
	if statusCode == http.StatusBadRequest ||
		statusCode == http.StatusUnauthorized ||
		statusCode == http.StatusForbidden ||
		statusCode == 419 {
		log.Println("[!] Possible CSRF token expiration. Refreshing token...")
		newToken, err := s.tokenManager.RefreshIfStale(csrfToken)
		if err != nil {
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
				"error": fmt.Sprintf("failed to refresh CSRF token: %v", err),
			})
		}

		statusCode, body, err = fetchData(s.httpClient, newToken, payload)
		if err != nil {
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
				"error": fmt.Sprintf("upstream retry failed: %v", err),
			})
		}
	}

	if statusCode != http.StatusOK {
		return c.Status(statusCode).JSON(fiber.Map{
			"error":       "upstream API returned non-200 status",
			"status_code": statusCode,
			"body":        string(body),
		})
	}

	c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)
	return c.Status(fiber.StatusOK).Send(body)
}

// @title           UzRailpass Proxy API
// @version         1.0
// @description     Go Fiber backend API for searching Uzbekistan Railways trains with automatic CSRF handling.
// @BasePath        /
func main() {
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
	}

	tokenManager, err := NewTokenManager(httpClient)
	if err != nil {
		log.Fatalf("[!] Startup error: %v", err)
	}

	srv := &Server{
		httpClient:   httpClient,
		tokenManager: tokenManager,
	}

	app := setupApp(srv)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("[+] Server listening on :%s", port)
	log.Fatal(app.Listen(":" + port))
}
