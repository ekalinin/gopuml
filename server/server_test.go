// SPDX-License-Identifier: MIT
// Provenance: original

package server_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ekalinin/gopuml"
	internal "github.com/ekalinin/gopuml/internal/server"
	"github.com/ekalinin/gopuml/server"
)

func request(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body)))
	return w
}

func TestNew(t *testing.T) {
	if h, err := server.New(server.Config{SecurityProfile: "unknown"}); err == nil || h != nil {
		t.Fatalf("invalid profile: handler %T, error %v", h, err)
	}
	include := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "Alice -> Bob\n")
	}))
	defer include.Close()
	src := "!include " + include.URL + "/sequence.iuml"
	for _, tt := range []struct {
		name, env string
		cfg       server.Config
		want      int
	}{
		{"default", "", server.Config{}, http.StatusBadRequest},
		{"inherited", "INSECURE", server.Config{}, http.StatusOK},
		{"override", "INSECURE", server.Config{SecurityProfile: "SANDBOX"}, http.StatusBadRequest},
		{"timeout", "INSECURE", server.Config{Timeout: time.Nanosecond}, http.StatusServiceUnavailable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PLANTUML_SECURITY_PROFILE", tt.env)
			h, err := server.New(tt.cfg)
			if err != nil {
				t.Fatal(err)
			}
			if w := request(t, h, http.MethodPost, "/svg", src); w.Code != tt.want {
				t.Errorf("status %d, want %d", w.Code, tt.want)
			}
		})
	}
}

func TestRenderRoutes(t *testing.T) {
	cli, err := internal.New(internal.Config{})
	if err != nil {
		t.Fatal(err)
	}
	h, err := server.New(server.Config{})
	if err != nil {
		t.Fatal(err)
	}
	const src = "Alice -> Bob"
	limited, err := server.New(server.Config{MaxBodySize: int64(len(src) - 1)})
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ method, path, body string }{
		{http.MethodPost, "/svg", src},
		{http.MethodGet, "/plantuml/svg/" + gopuml.Encode(src), ""},
	} {
		t.Run(tt.method, func(t *testing.T) {
			want := request(t, cli, tt.method, tt.path, tt.body)
			got := request(t, h, tt.method, tt.path, tt.body)
			if got.Code != http.StatusOK || got.Code != want.Code || got.Header().Get("Content-Type") != "image/svg+xml" {
				t.Fatalf("status %d, content type %q, want 200 and SVG", got.Code, got.Header().Get("Content-Type"))
			}
			if !bytes.Equal(got.Body.Bytes(), want.Body.Bytes()) {
				t.Error("SVG differs from the CLI handler")
			}
			for _, key := range []string{"Content-Type", "X-PlantUML-Diagram-Width", "X-PlantUML-Diagram-Height"} {
				v := got.Header()[key]
				if len(v) != 1 || v[0] == "" || !slices.Equal(v, want.Header()[key]) {
					t.Errorf("%s = %q, want %q", key, v, want.Header()[key])
				}
			}
			if w := request(t, limited, tt.method, tt.path, tt.body); w.Code != http.StatusRequestEntityTooLarge {
				t.Errorf("limited handler: status %d, want 413", w.Code)
			}
		})
	}
}
