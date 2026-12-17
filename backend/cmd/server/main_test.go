package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewServerAddr(t *testing.T) {
	tests := []struct {
		name, env, want string
	}{
		{"default when ADDR is empty", "", "localhost:8080"},
		{"ADDR overrides the default", ":9000", ":9000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ADDR", tt.env)
			if got := newServer().Addr; got != tt.want {
				t.Errorf("Addr = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewServerTimeouts(t *testing.T) {
	server := newServer()
	tests := []struct {
		name      string
		got, want time.Duration
	}{
		{"ReadHeaderTimeout", server.ReadHeaderTimeout, 5 * time.Second},
		{"ReadTimeout", server.ReadTimeout, 10 * time.Second},
		{"WriteTimeout", server.WriteTimeout, 10 * time.Second},
		{"IdleTimeout", server.IdleTimeout, 60 * time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %v, want %v", tt.got, tt.want)
			}
		})
	}
}

func TestServerSmoke(t *testing.T) {
	server := httptest.NewServer(newServer().Handler)
	defer server.Close()

	tests := []struct {
		name, method, path, body, want string
	}{
		{"health", http.MethodGet, "/healthz", "", `{"status":"ok"}`},
		{"calculate", http.MethodPost, "/api/v1/calculate", `{"operation":"add","operands":[5,3]}`, `{"result":8}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request, err := http.NewRequest(tt.method, server.URL+tt.path, strings.NewReader(tt.body))
			if err != nil {
				t.Fatal(err)
			}
			request.Header.Set("Content-Type", "application/json")

			response, err := server.Client().Do(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}

			if response.StatusCode != http.StatusOK {
				t.Errorf("status = %d, want 200", response.StatusCode)
			}
			if got := strings.TrimSpace(string(body)); got != tt.want {
				t.Errorf("body = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestRunServesUntilCancelled(t *testing.T) {
	addr := freeAddr(t)
	t.Setenv("ADDR", addr)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- run(ctx) }()
	waitUntilHealthy(t, addr)
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("run returned %v after a graceful shutdown, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("run did not stop after its context was cancelled")
	}
}

func TestRunReportsAnAddressInUse(t *testing.T) {
	listener := listen(t)
	defer listener.Close()
	t.Setenv("ADDR", listener.Addr().String())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := run(ctx); err == nil {
		t.Error("run returned nil, want an error")
	}
}

func listen(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return listener
}

func freeAddr(t *testing.T) string {
	t.Helper()
	listener := listen(t)
	defer listener.Close()
	return listener.Addr().String()
}

func waitUntilHealthy(t *testing.T, addr string) {
	t.Helper()
	client := http.Client{Timeout: time.Second}
	for range 100 {
		response, err := client.Get("http://" + addr + "/healthz")
		if err == nil {
			response.Body.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("server did not start")
}
