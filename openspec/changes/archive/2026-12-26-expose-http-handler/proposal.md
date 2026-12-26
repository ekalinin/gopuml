# Expose an embeddable HTTP handler

## Why

The server specification promises library use. `http-server/default-port` only checks startup and Go consumers outside the module cannot import `internal/server`.

## What Changes

- Provide `github.com/ekalinin/gopuml/server.New(Config) (http.Handler, error)` for use on an application's existing HTTP server.
- Expose the server profile, request size and timeout controls with the CLI server's defaults.

Out of scope:

- A second router, new endpoints, a public listener manager, TLS, authentication or exporting test callbacks.

## Capabilities

### Modified Capabilities

- `http-server` specifies how Go applications construct and host the existing handler.

## Impact

- **Code:** New public `server` package forwarding to `internal/server`.
- **Conformance:** Extend the startup checks with a separate consumer module. Keep existing HTTP references.
- **Compatibility:** The host owns the listener and shutdown. Existing CLI port, routes and routing prefixes remain unchanged.
