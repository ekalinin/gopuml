## 1. Cancellation in the preprocessor

- [x] 1.1 Extend `TestRenderCancelledContext` using a controlled URL include, cancel after the read begins and assert the request context ends and `errors.Is(err, context.Canceled)` holds (design D1).
- [x] 1.2 Pass the operation context through TIM and test a long finite `!while` with a deadline. Require early exit with `context.DeadlineExceeded`. Check that a profile-only timeout and an ordinary missing include retain their diagnostics (design D1).

## 2. Nested work and HTTP

- [x] 2.1 Thread the current context through embedded measurement and drawing. Inspect a diagram containing a nested class graph, end inspection, render successfully with a new context, then cancel a separate nested render and verify its layout stops (design D2).
- [x] 2.2 Use the real HTTP renderer with controlled slow work and a short handler deadline. Assert 503 and dependency termination, then render `Alice -> Bob` with status 200. Retain named dot and gogv cancellation controls (design D2).
- [x] 2.3 Document lifetime rules on the Go methods. Run the affected packages with `go test -race` and verify no cross-call cancellation (design D2).

## 3. Integration

- [x] 3.1 Run `make test wasm` and `make conformance REQUIRE=all GO_IN_IMAGE=1`. Require zero failures, no known differences that now pass and unchanged results for unrelated types (design D2).
- [x] 3.2 Check `README.md` counts against `conformance-report.md` and the format table against `site/index.html`, then run `make lint` and `make provenance` (design D2).
- [x] 3.3 With user approval, push the isolated branch, open a PR and verify the `test` and `conformance` jobs pass (design D2).
- [x] 3.4 Run `openspec validate propagate-render-cancellation --strict` and resolve any diagnostics (design D2).
