package http_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/rizalarfiyan/golang-boilerplate/internal/config"
	transport "github.com/rizalarfiyan/golang-boilerplate/internal/transport/http"
	"github.com/rs/zerolog"
)

func TestGeneratedRoutesValidationAndNativeMiddleware(t *testing.T) {
	cfg := &config.Config{AppName: "test", BodyLimit: 1024, RequestTimeout: time.Second, LoginRate: 100, RegisterRate: 100, RefreshRate: 100}
	server, err := transport.NewServer(cfg, transport.NewHandler(nil, nil, nil), zerolog.Nop(), context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer server.Shutdown()
	for _, test := range []struct {
		method, path, body, media string
		status                    int
	}{
		{"GET", "/health/live", "", "", 200},
		{"GET", "/unknown", "", "", 404},
		{"GET", "/api/v1/auth/me", "", "", 401},
		{"POST", "/api/v1/auth/register", `{`, "application/json", 400},
		{"POST", "/api/v1/auth/register", `{}`, "application/json", 422},
		{"POST", "/api/v1/auth/register", `{"name":"Ana","email":"ana@example.com","password":"a secure password","role":"admin"}`, "application/json", 422},
		{"POST", "/api/v1/auth/register", `{"name":"Ana","NAME":"Admin","email":"ana@example.com","password":"a secure password"}`, "application/json", 422},
		{"POST", "/api/v1/auth/register", `{}`, "text/plain", 415},
	} {
		t.Run(test.path+test.media+string(rune(test.status)), func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			if test.media != "" {
				request.Header.Set("Content-Type", test.media)
			}
			response, err := server.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			raw, _ := io.ReadAll(response.Body)
			if response.StatusCode != test.status {
				t.Fatalf("status %d expected %d: %s", response.StatusCode, test.status, raw)
			}
			if test.status >= 400 {
				var envelope map[string]any
				if err = json.Unmarshal(raw, &envelope); err != nil || envelope["success"] != false || envelope["request_id"] == "" {
					t.Fatalf("invalid envelope: %s", raw)
				}
			}
		})
	}
}
func TestLoginRateLimitUsesStandardError(t *testing.T) {
	cfg := &config.Config{AppName: "test", BodyLimit: 1024, RequestTimeout: time.Second, LoginRate: 1, RegisterRate: 1, RefreshRate: 1}
	server, err := transport.NewServer(cfg, transport.NewHandler(nil, nil, nil), zerolog.Nop(), context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer server.Shutdown()
	for i := 0; i < 2; i++ {
		request := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader("{}"))
		request.Header.Set("Content-Type", "application/json")
		response, err := server.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if i == 1 && (response.StatusCode != 429 || response.Header.Get("Retry-After") == "") {
			t.Fatalf("invalid limiter response %+v", response)
		}
	}
}
