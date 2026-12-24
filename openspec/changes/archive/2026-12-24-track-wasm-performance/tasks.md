## 1. Measure the bundles

- [x] 1.1 Run the standard site build. Add deterministic size accounting for both module trees and test it against the raw files and a fixed gzip setting, including the playground catalog (design D1).
- [x] 1.2 Serve each variant under `/gopuml/`. Verify encoded body sizes independently, no renderer requests before focus, no library channel on the plain edit and fewer plain-edit bytes for the playground (design D1).

## 2. Publish browser measurements

- [x] 2.1 Measure three fresh visits per variant with `Alice -> Bob : hello`, a `tupadr3/font-awesome/server` sprite edit and a repeat. Verify actual SVG downloads match and the repeat fetches no channel (design D2).
- [x] 2.2 Publish raw samples and medians from the Chrome job. Test that equal byte totals fail the plain-edit comparison, slower valid timings remain informational and a failed check still produces diagnostics (design D2).
- [x] 2.3 Document the local command, compression, timing boundaries and the difference between encoded transfer and raw module size. Reproduce the report from a clean site build (design D2).

## 3. Integration

- [x] 3.1 Run `make test wasm`. Check that all existing scenarios still have cases (design D2).
- [x] 3.2 Check `README.md` counts against `conformance-report.md` and the format table against `site/index.html`, then run `make lint` and `make provenance` (design D2).
- [x] 3.3 With user approval, push the isolated branch, open a PR and verify the `test` and `conformance` jobs pass (design D2).
- [x] 3.4 Run `openspec validate track-wasm-performance --strict` and resolve any diagnostics (design D2).
