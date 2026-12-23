## 1. Bound each browser asset read

- [x] 1.1 Extend the existing delayed-read browser cases for a stalled `puml.spm` and stalled `sprite.spm` body. Advance controlled time past the deadline and require an aborted read, current-source error and no SVG download (design D1).
- [x] 1.2 Apply the limit through body consumption and clear the timer on success, rejection and abort. Verify the next edit retries the failed channel once, reuses successful data and matches standalone output (design D1).

## 2. Check supersession and input latency

- [x] 2.1 Queue `Alice -> Bob : plain` during a stalled sprite read. Verify only its matching SVG appears without another edit. Select Gantt in a separate run and verify preview, link and status stay unchanged through the timeout (design D2).
- [x] 2.2 Run the Chrome tests with the local site and record warm input delay and main-thread tasks for the same large class and small sequence fixtures. Document the timeout, retry and the worker recommendation with these results (design D2).
- [x] 2.3 Before archive, compare the delta against the synchronized on-demand library specification and verify all its example, failure, cache and download checks remain intact (design D2).

## 3. Integration

- [x] 3.1 Run `make test wasm`. Check that all existing scenarios still have cases (design D2).
- [x] 3.2 Check `README.md` counts against `conformance-report.md` and the format table against `site/index.html`, then run `make lint` and `make provenance` (design D2).
- [x] 3.3 With user approval, push the isolated branch, open a PR and verify the `test` and `conformance` jobs pass (design D2).
- [x] 3.4 Run `openspec validate improve-playground-responsiveness --strict` and resolve any diagnostics (design D2).
