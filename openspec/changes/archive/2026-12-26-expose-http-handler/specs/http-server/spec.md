## MODIFIED Requirements

### Requirement: Starting the server

The CLI SHALL start the server with `--http-server[:port]`, defaulting to 8080. Go consumers SHALL be able to serve the same routes using `github.com/ekalinin/gopuml/server` and `New(Config) (http.Handler, error)` without opening a port during construction. Config SHALL expose `SecurityProfile`, `MaxBodySize` and `Timeout` with existing server defaults and reject unknown explicit profiles.

#### Scenario: Default port

- **WHEN** the CLI runs `plantuml --http-server`
- **THEN** the server accepts rendering requests on port 8080
- **AND** a Go application may instead mount a zero-config handler on its own listener and receive SVG for `POST /svg` with `Alice -> Bob` without requiring port 8080
