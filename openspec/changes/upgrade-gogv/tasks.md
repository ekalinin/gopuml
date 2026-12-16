## 1. Conformance cases first

- [x] 1.1 Record the base commit, Go version, CLI and both WASM builds. Run `make reference` and `make conformance REQUIRE=all` on the base. Save the report and outputs for all 13 cases in the design and confirm the references have no tracked changes (design D1).
- [x] 1.2 Reuse `dot-diagram/png-without-dot.go.yaml` and `png-named-dot.go.yaml`. The pinned Graphviz lacks reproducible PNG output. Reproduce the 181 by 26 crash image and CLI exit 200 on `digraph G {`, `a -> b`, `}` in `@startdot`. Check the existing SVG diagnostic and named-engine controls. Run `TestScenarioCoverage` and `TestGoCaseTestsExist` (design D2).

## 2. Upgrade the engine and verify direct PNG

- [x] 2.1 Pin gogv v0.5.0 in `go.mod` and `go.sum`. Check `go list -m github.com/ekalinin/gogv` and `plantuml --check-graphviz` without `GRAPHVIZ_DOT`. Confirm a named executable still reports its own version. Update `NOTICE` with the glyph attribution and OFL text from the tag (design D1, D4).
- [x] 2.2 Exercise a genuinely unsupported format in `TestGogvRenderFormatFailures`. Return clean built-in PNG bytes for `a -> b` and `a -> 1b`. Decode both from byte zero and check that SVG still carries the expected warning for `1b` and syntax text for `a ->` (design D2).
- [x] 2.3 Update `internal/directdot` and its package documentation. Verify `TestDotPNGWithoutNamedDot` against the engine's graph bytes, decoded 83 by 155 bounds and successful image status. Keep `TestDotPNGNamedDot` byte-preserving and test empty output, timeout, cancellation and a missing executable (design D3).
- [x] 2.4 Update `TestDotPNGWithoutDot`, `TestRenderMissingGraphviz` and `TestRealRenderStatuses`. Require identical file and pipe PNGs, exit 0, Go success and HTTP 200 with matching MIME type and size headers. For `a ->` before `}` require a diagnostic PNG, CLI exit 200, `ErrGraphvizFailed` and HTTP 503 (design D3).
- [x] 2.5 Extend `TestWasmDotDiagram` and `tools/site/testdata/browser/library.spec.mjs`. Compare valid PNG bytes and dimensions across native, standalone and playground builds with the same Go version. Verify `graphviz-failed` plus image bytes for malformed DOT, Cyrillic labels in PNG and successful SVG suppression under `SANDBOX` (design D3).

## 3. Check layout changes and delivery costs

- [x] 3.1 Run the full comparison with the original exception list. Compare each case and format with the base report. Remove only confirmed passes for gogv#28 and gogv#46. Review other changed results, including the remaining unsupported styles in `dot-diagram/documentation-styles`, and correct outdated reasons. Leave references and tolerances intact (design D1).
- [ ] 3.2 Run `make conformance REQUIRE=all GO_IN_IMAGE=1` on linux/amd64 and `make conformance REQUIRE=all` natively on arm64. Verify zero failures, no known differences that now pass and unchanged results for unrelated diagrams. Keep the resulting `conformance-report.md` (design D1).
- [x] 3.3 Run `make bench-compare BASE=<base>` on the implementation commit. Record time, bytes and allocations per type. Investigate any increase over 5% in median bytes or allocations per operation and pass the existing comparison (design D4).
- [x] 3.4 Build `make wasm site SITE_OUT=dist/gopuml` for base and candidate. Compare raw and gzip sizes for both modules and median cold first-edit latency on the same class diagram. Check all menu previews against the corresponding live SVGs and review differences from the base. Run `npm ci --ignore-scripts` and `npm test` in `tools/site/testdata/browser` and confirm no WASM fetch before focus (design D4).
- [x] 3.5 Document the PNG behavior, font coverage and verified corpus counts in `README.md`. Align the `site/index.html` format table with it while identifying the published build's limits. Keep historical notes and measurements intact. Run `TestLandingPage` and `TestReleaseNotes`, accounting for the old named-dot requirement in historical rows (design D4).

## 4. Integration

- [x] 4.1 Run `make lint test provenance wasm` and verify that the full suite, provenance checks and WASM build pass together (design D4).
- [ ] 4.2 With user approval, push the isolated branch and open one PR with the case comparison and measured costs. Verify the `test`, `conformance` and `benchmark` jobs pass (design D4).
- [x] 4.3 Run `openspec validate upgrade-gogv --strict` and resolve any diagnostics (design D1).
