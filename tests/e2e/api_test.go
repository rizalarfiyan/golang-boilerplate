//go:build e2e

package e2e_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	api "github.com/rizalarfiyan/golang-boilerplate/internal/generated/api"
	"github.com/rizalarfiyan/golang-boilerplate/tests/testenv"
)

type client struct {
	t    *testing.T
	base string
}

func (c client) request(method, path, token, body string, status int) map[string]any {
	c.t.Helper()
	request, err := http.NewRequest(method, c.base+path, strings.NewReader(body))
	if err != nil {
		c.t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := (&http.Client{Timeout: 5 * time.Second}).Do(request)
	if err != nil {
		c.t.Fatal(err)
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(response.Body)
	if response.StatusCode != status {
		c.t.Fatalf("%s %s status %d expected %d: %s", method, path, response.StatusCode, status, raw)
	}
	if status == 204 {
		if len(raw) != 0 {
			c.t.Fatal("204 has body")
		}
		return nil
	}
	spec, err := api.GetSwagger()
	if err != nil {
		c.t.Fatal(err)
	}
	spec.Servers = nil
	router, err := gorillamux.NewRouter(spec)
	if err != nil {
		c.t.Fatal(err)
	}
	route, params, err := router.FindRoute(request)
	if err != nil {
		c.t.Fatal(err)
	}
	validation := &openapi3filter.ResponseValidationInput{RequestValidationInput: &openapi3filter.RequestValidationInput{Request: request, PathParams: params, Route: route}, Status: response.StatusCode, Header: response.Header}
	validation.SetBodyBytes(raw)
	if err = openapi3filter.ValidateResponse(context.Background(), validation); err != nil {
		c.t.Fatalf("response violates OpenAPI: %v", err)
	}
	var result map[string]any
	if err = json.Unmarshal(raw, &result); err != nil {
		c.t.Fatal(err)
	}
	if status >= 400 {
		if result["request_id"] == "" || result["success"] != false {
			c.t.Fatal("invalid error envelope")
		}
	}
	return result
}
func data(result map[string]any) map[string]any { return result["data"].(map[string]any) }
func build(t *testing.T, destination, target string) {
	t.Helper()
	command := exec.Command("go", "build", "-o", destination, target)
	command.Dir = testenv.Root()
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, output)
	}
}
func TestAPIWorkflow(t *testing.T) {
	dsn, _ := testenv.Database(t)
	t.Setenv("DATABASE_URL", dsn)
	t.Setenv("JWT_SECRET", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{42}, 32)))
	t.Setenv("APP_ENV", "test")
	t.Setenv("REDIS_ENABLED", "false")
	t.Setenv("RATE_LOGIN", "100")
	t.Setenv("RATE_REGISTER", "100")
	t.Setenv("RATE_REFRESH", "100")
	t.Setenv("HTTP_REQUEST_TIMEOUT", "2s")
	t.Setenv("SHUTDOWN_TIMEOUT", "2s")
	directory := t.TempDir()
	apiBinary := filepath.Join(directory, "api")
	adminBinary := filepath.Join(directory, "admin")
	build(t, apiBinary, "./cmd/api")
	build(t, adminBinary, "./cmd/admin")
	// Exercise the actual operator entry point with a terminal-backed hidden password prompt.
	command := exec.Command(adminBinary, "-name", "Admin", "-email", "admin@example.com")
	terminal, err := pty.Start(command)
	if err != nil {
		t.Fatal(err)
	}
	defer terminal.Close()
	prompt := make(chan error, 1)
	go func() { reader := bufio.NewReader(terminal); _, err := reader.ReadString(':'); prompt <- err }()
	select {
	case err = <-prompt:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		command.Process.Kill()
		t.Fatal("admin password prompt timed out")
	}
	terminal.Write([]byte("a secure operator password\n"))
	if err = command.Wait(); err != nil {
		t.Fatal("provision failed", err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().(*net.TCPAddr)
	port := address.Port
	listener.Close()
	t.Setenv("APP_HOST", "127.0.0.1")
	t.Setenv("APP_PORT", fmt.Sprint(port))
	command = exec.Command(apiBinary)
	logfile, err := os.Create(filepath.Join(directory, "api.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer logfile.Close()
	command.Stdout = logfile
	command.Stderr = logfile
	if err = command.Start(); err != nil {
		t.Fatal(err)
	}
	stopped := false
	defer func() {
		if !stopped {
			command.Process.Kill()
			command.Wait()
		}
	}()
	c := client{t, fmt.Sprintf("http://127.0.0.1:%d", port)}
	ready := false
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
		response, err := http.Get(c.base + "/health/ready")
		if err == nil {
			response.Body.Close()
			if response.StatusCode == 200 {
				ready = true
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !ready {
		t.Fatal("API did not become ready")
	}
	c.request("GET", "/health/live", "", "", 200)
	c.request("GET", "/api/v1/auth/me", "", "", 401)
	password := "a secure end user password"
	body := `{"name":"Ana","email":" ANA@example.com ","password":"` + password + `"}`
	registered := data(c.request("POST", "/api/v1/auth/register", "", body, 201))
	id := registered["id"].(string)
	c.request("POST", "/api/v1/auth/register", "", body, 409)
	c.request("POST", "/api/v1/auth/register", "", `{"name":"X","email":"other@example.com","password":"a secure end user password","role":"admin"}`, 422)
	c.request("POST", "/api/v1/auth/login", "", `{"email":"ana@example.com","password":"wrong"}`, 401)
	loginBody := `{"email":"ANA@example.com","password":"` + password + `"}`
	tokens := data(c.request("POST", "/api/v1/auth/login", "", loginBody, 200))
	access := tokens["access_token"].(string)
	refresh := tokens["refresh_token"].(string)
	c.request("GET", "/api/v1/auth/me", refresh, "", 401)
	c.request("GET", "/api/v1/auth/me", access, "", 200)
	c.request("GET", "/api/v1/users", access, "", 403)
	c.request("GET", "/api/v1/users/550e8400-e29b-41d4-a716-446655440000", access, "", 403)
	c.request("PATCH", "/api/v1/users/"+id, access, `{"name":"Updated"}`, 200)
	rotated := data(c.request("POST", "/api/v1/auth/refresh", "", `{"refresh_token":"`+refresh+`"}`, 200))
	c.request("POST", "/api/v1/auth/refresh", "", `{"refresh_token":"`+refresh+`"}`, 401)
	c.request("POST", "/api/v1/auth/refresh", "", `{"refresh_token":"`+rotated["refresh_token"].(string)+`"}`, 401)
	// Logout uses a fresh session so reuse revocation cannot mask its behavior.
	logoutTokens := data(c.request("POST", "/api/v1/auth/login", "", loginBody, 200))
	logoutAccess := logoutTokens["access_token"].(string)
	c.request("POST", "/api/v1/auth/logout", logoutAccess, "", 204)
	c.request("POST", "/api/v1/auth/logout", logoutAccess, "", 204)
	c.request("GET", "/api/v1/auth/me", logoutAccess, "", 200)
	c.request("POST", "/api/v1/auth/refresh", "", `{"refresh_token":"`+logoutTokens["refresh_token"].(string)+`"}`, 401)
	admin := data(c.request("POST", "/api/v1/auth/login", "", `{"email":"admin@example.com","password":"a secure operator password"}`, 200))["access_token"].(string)
	c.request("GET", "/api/v1/users?page=1&limit=10&search=Ana", admin, "", 200)
	c.request("GET", "/api/v1/users?page=0", admin, "", 422)
	c.request("GET", "/api/v1/users/not-a-uuid", admin, "", 400)
	c.request("POST", "/api/v1/users", admin, `{"name":"Created","email":"created@example.com","password":"a secure initial password"}`, 201)
	c.request("GET", "/api/v1/users/"+id, admin, "", 200)
	c.request("DELETE", "/api/v1/users/"+id, admin, "", 204)
	c.request("GET", "/api/v1/auth/me", access, "", 401)
	c.request("GET", "/api/v1/users/"+id, admin, "", 404)
	c.request("POST", "/api/v1/auth/register", "", body, 201)
	c.request("GET", "/api/v1/auth/me", access, "", 401)
	adminID := data(c.request("GET", "/api/v1/auth/me", admin, "", 200))["id"].(string)
	c.request("DELETE", "/api/v1/users/"+adminID, admin, "", 409)
	// Exactly one concurrent refresh succeeds and reuse revokes the winning replacement.
	concurrent := data(c.request("POST", "/api/v1/auth/login", "", loginBody, 200))["refresh_token"].(string)
	var wg sync.WaitGroup
	results := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Go(func() {
			response, err := http.Post(c.base+"/api/v1/auth/refresh", "application/json", strings.NewReader(`{"refresh_token":"`+concurrent+`"}`))
			if err != nil {
				t.Error(err)
				return
			}
			io.Copy(io.Discard, response.Body)
			response.Body.Close()
			results <- response.StatusCode
		})
	}
	wg.Wait()
	close(results)
	counts := map[int]int{}
	for status := range results {
		counts[status]++
	}
	if counts[200] != 1 || counts[401] != 1 {
		t.Fatalf("concurrent refresh results %v", counts)
	}
	if err = command.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	select {
	case err = <-done:
		stopped = true
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown timed out")
	}
	raw, _ := os.ReadFile(logfile.Name())
	if bytes.Contains(raw, []byte(password)) || bytes.Contains(raw, []byte(access)) {
		t.Fatal("credentials leaked to logs")
	}
	// The maintenance command can be repeated after the API process exits.
	for i := 0; i < 2; i++ {
		cleanup := exec.CommandContext(context.Background(), adminBinary, "-action", "prune-sessions")
		if err = cleanup.Run(); err != nil {
			t.Fatal("maintenance failed", err)
		}
	}
}
