## 1. Conformance cases first

- [x] 1.1 Extend the Go cases behind `dot-diagram/png-without-dot` and `library-api/missing-graphviz`. With `digraph G {`, `a -> b`, `}` between DOT delimiters, assert CLI exit 200 with the 181 by 26 error PNG and a typed Go failure with image bytes. Check `TestScenarioCoverage` (design D1).
- [x] 1.2 Extend the mapped syntax and WASM tests with a sandbox-denied `!include https://example.invalid/style.iuml` on line 2 and a missing host file. Check that both retain line 2 and only the rejection matches access denial (design D2).

## 2. Preserve causes through the adapters

- [x] 2.1 Compare PSystemDot and FileImageData with the direct exporter. Return typed missing, timeout and failure causes with images. Exercise empty output, write failure and cancellation, keeping the CLI streams and suppressed SVG test unchanged (design D1).
- [x] 2.2 Test `POST /png` with the real renderer and the DOT input above. Require 503 with PNG bytes, 200 for `Alice -> Bob` and 400 for invalid raw source. Keep syntax errors on `POST /render` at 200. Check both WASM builds return `graphviz-failed` for the crash (design D1).
- [x] 2.3 Preserve the TIM denial through inspection and rendering, prioritize it in WASM, document concurrent image and error returns, and verify the line, classification and absence of resolved local paths (design D2).

## 3. Integration

- [x] 3.1 Run `make test wasm` and `make conformance REQUIRE=all` (add `GO_IN_IMAGE=1` on linux/amd64 as in CI, run natively on arm64 per README). Require zero failures, no known differences that now pass and unchanged results for unrelated types (design D2).
- [x] 3.2 Check `README.md` counts against `conformance-report.md` and the format table against `site/index.html`, then run `make lint` and `make provenance` (design D2).
- [ ] 3.3 With user approval, push the isolated branch, open a PR and verify the `test` and `conformance` jobs pass (design D2).
- [x] 3.4 Run `openspec validate preserve-render-errors-across-apis --strict` and resolve any diagnostics (design D2).
