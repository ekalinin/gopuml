// SPDX-License-Identifier: MIT
// Provenance: original

// Package server provides the PlantUML HTTP routes of gopuml's --http-server
// for use in an existing Go HTTP server.
package server

import (
	"net/http"
	"time"

	internal "github.com/ekalinin/gopuml/internal/server"
)

// Config configures the HTTP handler. The zero value uses the CLI defaults.
type Config struct {
	// SecurityProfile controls access to files and URLs. An empty value uses
	// PLANTUML_SECURITY_PROFILE, or INTERNET if unset or unrecognized.
	SecurityProfile string
	// MaxBodySize limits request bodies and decoded sources in bytes.
	// Nonpositive values select 1 MiB. Larger requests get HTTP 413.
	MaxBodySize int64
	// Timeout limits each request, including the upload and rendering.
	// Nonpositive values select 60 seconds. Timeouts get HTTP 503.
	Timeout time.Duration
}

// New returns a handler for the same routes as --http-server, with or
// without the /plantuml prefix. It does not open a listener. An unknown
// explicit security profile returns a nil handler and an error.
func New(cfg Config) (http.Handler, error) {
	h, err := internal.New(internal.Config{
		SecurityProfile: cfg.SecurityProfile,
		MaxBodySize:     cfg.MaxBodySize,
		Timeout:         cfg.Timeout,
	})
	if err != nil {
		return nil, err
	}
	return h, nil
}
