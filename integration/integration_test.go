//go:build integration

// Package integration tests the built service binary as a black box over HTTP.
package integration

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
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
)

var baseURL string

// service is the running binary under test, shared by all tests.
var service struct {
	cmd  *exec.Cmd
	mu   sync.Mutex
	logs []string
	done chan error
}

func TestMain(m *testing.M) {
	code, err := run(m)
	if err != nil {
		fmt.Fprintln(os.Stderr, "integration setup failed:", err)
		os.Exit(1)
	}
	os.Exit(code)
}

func run(m *testing.M) (int, error) {
	dir, err := os.MkdirTemp("", "calculator-it")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(dir)

	bin := filepath.Join(dir, "calculator")
	build := exec.Command("go", "build", "-o", bin, "../cmd/calculator")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		return 0, fmt.Errorf("build: %w", err)
	}

	port, err := freePort()
	if err != nil {
		return 0, err
	}
	baseURL = fmt.Sprintf("http://127.0.0.1:%d", port)

	service.cmd = exec.Command(bin)
	service.cmd.Env = append(os.Environ(), fmt.Sprintf("PORT=%d", port))
	stdout, err := service.cmd.StdoutPipe()
	if err != nil {
		return 0, err
	}
	if err := service.cmd.Start(); err != nil {
		return 0, fmt.Errorf("start: %w", err)
	}
	service.done = make(chan error, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			service.mu.Lock()
			service.logs = append(service.logs, scanner.Text())
			service.mu.Unlock()
		}
		service.done <- service.cmd.Wait()
	}()
	defer service.cmd.Process.Kill()

	if err := waitHealthy(10 * time.Second); err != nil {
		return 0, err
	}
	return m.Run(), nil
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

func waitHealthy(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp, err := http.Get(baseURL + "/healthz")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("service not healthy after %s", timeout)
}

func calculate(t *testing.T, body string) (int, map[string]any) {
	t.Helper()
	resp, err := http.Post(baseURL+"/api/v1/calculate", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var decoded map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	return resp.StatusCode, decoded
}

// REQ-001 – REQ-004, REQ-008
func TestCalculateAllOperations(t *testing.T) {
	tests := []struct {
		op   string
		want float64
	}{
		{"add", 12},
		{"subtract", 8},
		{"multiply", 20},
		{"divide", 5},
	}
	for _, tt := range tests {
		t.Run(tt.op, func(t *testing.T) {
			status, body := calculate(t, fmt.Sprintf(`{"operation":%q,"a":10,"b":2}`, tt.op))
			if status != http.StatusOK {
				t.Fatalf("status = %d, body = %v", status, body)
			}
			if body["result"] != tt.want {
				t.Errorf("result = %v, want %v", body["result"], tt.want)
			}
		})
	}
}

// REQ-005, REQ-006, REQ-008
func TestCalculateErrorResponses(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
	}{
		{"REQ-005 division by zero", `{"operation":"divide","a":1,"b":0}`, http.StatusUnprocessableEntity},
		{"REQ-006 unknown operation", `{"operation":"sqrt","a":1,"b":0}`, http.StatusUnprocessableEntity},
		{"REQ-008 invalid JSON", `not json`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := calculate(t, tt.body)
			if status != tt.status {
				t.Errorf("status = %d, want %d", status, tt.status)
			}
			if _, ok := body["error"].(string); !ok {
				t.Errorf("missing error message in %v", body)
			}
		})
	}
}

// REQ-010
func TestStructuredRequestLog(t *testing.T) {
	calculate(t, `{"operation":"add","a":1,"b":1}`)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		service.mu.Lock()
		for _, line := range service.logs {
			var entry map[string]any
			if json.Unmarshal([]byte(line), &entry) == nil &&
				entry["msg"] == "request" && entry["path"] == "/api/v1/calculate" {
				service.mu.Unlock()
				return
			}
		}
		service.mu.Unlock()
		time.Sleep(20 * time.Millisecond)
	}
	t.Error("no JSON request log line for /api/v1/calculate found on stdout")
}

// REQ-012 – declared last on purpose: Go runs tests in source order and this
// test stops the shared service.
func TestGracefulShutdown(t *testing.T) {
	if err := service.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-service.done:
		if err != nil {
			t.Fatalf("service exited with error: %v", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("service did not stop within 15s after SIGTERM")
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	if last := service.logs[len(service.logs)-1]; !strings.Contains(last, `"msg":"stopped"`) {
		t.Errorf("last log line = %s, want stopped message", last)
	}
}
