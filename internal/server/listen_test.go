// SPDX-License-Identifier: MIT
// Provenance: original

package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestListenAddr(t *testing.T) {
	for _, tt := range []struct {
		values []string
		want   string
	}{
		{nil, ":8080"},
		{[]string{"9000"}, ":9000"},
		{[]string{"0"}, ":0"},
		{[]string{"9000", "127.0.0.1"}, "127.0.0.1:9000"},
		{[]string{"9000", "::1"}, "[::1]:9000"},
	} {
		got, err := ListenAddr(tt.values...)
		if err != nil || got != tt.want {
			t.Errorf("ListenAddr(%q) = %q, %v; want %q", tt.values, got, err, tt.want)
		}
	}
	for _, bad := range []string{"", "http", "-1", "65536"} {
		if _, err := ListenAddr(bad); err == nil {
			t.Errorf("ListenAddr(%q): no error", bad)
		}
	}
}

// serveInBackground runs Serve on ln and returns a function that stops it
// and returns Serve's result.
func serveInBackground(t *testing.T, ln net.Listener) func() error {
	t.Helper()
	h, err := New(Config{Render: (&fakeRenderer{}).render})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, ln, h, nil) }()
	return func() error {
		cancel()
		select {
		case err := <-done:
			return err
		case <-time.After(10 * time.Second):
			t.Fatal("Serve did not return")
			return nil
		}
	}
}

func checkServerInfo(t *testing.T, url string) {
	t.Helper()
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Get(url + "/serverinfo")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || string(body) != infoBody {
		t.Errorf("status %d, body %q", resp.StatusCode, body)
	}
}

func TestHTTPServerDefaultPort(t *testing.T) {
	t.Run("embedded", testEmbeddedServer)
	t.Run("CLI", testDefaultPort)
}

// Compile the README example outside the gopuml module, where importing
// internal/server is forbidden. The test owns its listener even if the
// CLI's default port is in use.
func testEmbeddedServer(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, _ := strings.Cut(string(readme), "## HTTP server\n")
	section, _, _ = strings.Cut(section, "\n## ")
	_, code, _ := strings.Cut(section, "```go\n")
	example, _, ok := strings.Cut(code, "\n```")
	if !ok {
		t.Fatal("missing HTTP server example in README.md")
	}
	sum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	test, err := os.ReadFile("testdata/embedded_test.go")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	mod := fmt.Sprintf(`module example.com/consumer

go 1.26.0

require github.com/ekalinin/gopuml v0.0.0

replace github.com/ekalinin/gopuml => %q
`, root)
	files := map[string][]byte{
		"go.mod":           []byte(mod),
		"go.sum":           sum,
		"main.go":          []byte(example),
		"embedded_test.go": test,
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.CommandContext(t.Context(), "go", "test", "-mod=mod", "-count=1", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("external HTTP server example: %v\n%s", err, out)
	}
}

func testDefaultPort(t *testing.T) {
	addr, err := ListenAddr()
	if err != nil || addr != ":8080" {
		t.Fatalf("default address %q, %v", addr, err)
	}
	if DefaultPort != 8080 {
		t.Fatalf("DefaultPort %d", DefaultPort)
	}
	// Serve on the default port, on the loopback interface only.
	ln, err := net.Listen("tcp", "127.0.0.1"+addr)
	if errors.Is(err, syscall.EADDRINUSE) {
		t.Skipf("port 8080 is in use: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	stop := serveInBackground(t, ln)
	checkServerInfo(t, "http://127.0.0.1:8080")
	if err := stop(); err != nil {
		t.Errorf("Serve: %v", err)
	}
}

func TestServeOnFreePort(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	stop := serveInBackground(t, ln)
	url := "http://" + ln.Addr().String()
	checkServerInfo(t, url)
	if err := stop(); err != nil {
		t.Errorf("Serve: %v", err)
	}
	if _, err := http.Get(url + "/serverinfo"); err == nil {
		t.Error("the server still answers after the context is done")
	}
}

func TestListenAndServe(t *testing.T) {
	h, err := New(Config{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if err := ListenAndServe(ctx, "127.0.0.1:0", h, nil); err != nil {
		t.Errorf("ListenAndServe: %v", err)
	}
	if err := ListenAndServe(context.Background(), "127.0.0.1:http-nope", h, nil); err == nil {
		t.Error("no error for a bad address")
	}
}
