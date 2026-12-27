# Design

## Context

PicoWebServer is already implemented by `internal/server.New`, `Serve` and `internal/cli.serve`. The internal handler imports the root gopuml package. Go import rules prevent outside applications from constructing it.

## Goals / Non-Goals

Offer a standard handler with one source of route behavior. No new Java code, HTTP lifecycle, middleware, logging API or renderer injection is necessary.

## Decisions

### D1. Expose a narrow public package

Add `server/server.go` as a leaf importing the internal handler. Map `SecurityProfile string`, `MaxBodySize int64` and `Timeout time.Duration` directly to internal Config. Return `nil, err` on construction failure to avoid a non-nil interface containing a nil pointer. Delegate profile parsing and defaults to the existing constructor.

Alternative: Importing the handler from the root package introduces an import cycle. A type alias would also export callbacks intended for internal wiring.

### D2. Prove the outside-module contract

Compile and exercise a minimal consumer with a different module path and local replacement. Use the standard library HTTP test server to verify raw and encoded routes, prefix support, profile defaults and configured limits. Include a working README mux example and show that the caller selects the address.

Alternative: An external test package inside gopuml still has access to internal imports and cannot prove the public boundary.

## Risks / Trade-offs

API commitments outlive implementation changes. Keep only the three documented controls public, and exercise the CLI and embedded handler with the same inputs.
