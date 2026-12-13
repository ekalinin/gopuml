# Preserve render errors across APIs

## Why

With no named `dot`, `dot-diagram/png-without-dot` produces the expected 181 by 26 crash image, yet the same input gave HTTP 200 and a null JavaScript error. The corpus checks CLI output and `library-api/missing-graphviz` covers classes, leaving direct DOT failures and the cause of denied includes untested across interfaces.

## What Changes

- Return the diagnostic image with the original layout error, including missing, failed and timed-out engines.
- Preserve the classification of a denied include alongside its source line and safe diagnostic.
- Report render failures through HTTP and JavaScript while keeping CLI output and exit codes stable.

Out of scope:

- Changes to the Graphviz backend, DOT warnings, sandbox permissions, image content or supported formats.

## Capabilities

### Modified Capabilities

- `library-api` preserves typed causes even when a renderer supplies an image.
- `http-server` distinguishes a crash image from a successful response.
- `wasm-build` reports specific error kinds alongside image bytes.

## Impact

- **Code:** `internal/directdot`, `internal/tim`, `internal/engine`, the root Go package, CLI, HTTP and WASM adapters.
- **Conformance:** Extend existing Go cases, including the real HTTP handler. No new Java reference is needed for the Go error identity or environment-dependent DOT failure.
- **Compatibility:** Clients relying on false success will now receive an error. Existing syntax diagnostics and the CLI contract remain intact.
