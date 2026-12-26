## 1. Expose the constructor

- [x] 1.1 Add the public constructor and Config with provenance and package docs. Check zero values, explicit overrides and a nil handler with an error for an invalid profile (design D1).
- [x] 1.2 Test `POST /svg` with `Alice -> Bob` and the prefixed encoded GET against the existing handler. Compare status, MIME type, dimensions and bytes. Verify a small configured body limit returns 413 (design D1).

## 2. Verify embedding

- [x] 2.1 Build a separate consumer module using a local replacement in tests. Instantiate a handler on an ephemeral listener and run the request in CI without importing internal packages or downloading new dependencies (design D2).
- [x] 2.2 Extend the mapped startup tests, check normal CLI startup still uses port 8080 by default and exercise the README mux example without binding that port. Verify inherited profile and custom timeout behavior (design D2).

## 3. Integration

- [x] 3.1 Run `make test wasm`. Check that all existing scenarios still have cases (design D2).
- [x] 3.2 Check `README.md` counts against `conformance-report.md` and the format table against `site/index.html`, then run `make lint` and `make provenance` (design D2).
- [x] 3.3 With user approval, push the isolated branch, open a PR and verify the `test` and `conformance` jobs pass (design D2).
- [x] 3.4 Run `openspec validate expose-http-handler --strict` and resolve any diagnostics (design D2).
