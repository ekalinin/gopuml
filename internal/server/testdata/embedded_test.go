// SPDX-License-Identifier: MIT
// Provenance: original

package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ekalinin/gopuml"
)

func TestEmbedding(t *testing.T) {
	srv := httptest.NewServer(routes())
	defer srv.Close()
	const source = "Alice -> Bob"
	for _, tt := range []struct{ method, path, body string }{
		{http.MethodPost, "/svg", source},
		{http.MethodGet, "/plantuml/svg/" + gopuml.Encode(source), ""},
	} {
		t.Run(tt.method, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), tt.method, srv.URL+tt.path, strings.NewReader(tt.body))
			if err != nil {
				t.Fatal(err)
			}
			resp, err := srv.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			svg, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/svg+xml" ||
				!bytes.Contains(svg, []byte(">Alice</text>")) || !bytes.Contains(svg, []byte(">Bob</text>")) {
				t.Errorf("%s returned %s without the expected SVG", tt.path, resp.Status)
			}
		})
	}
}
