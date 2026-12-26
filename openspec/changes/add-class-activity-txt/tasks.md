## 1. Conformance cases first

- [x] 1.1 Read the pinned Java text exporters. Move the `output-formats: TXT for a class diagram` mapping from `txt-class-unsupported.go.yaml` to the existing `diagram-source/class-detected` case, replacing its rejection test with TXT success and a UTXT control. Retain `activity-detected`. Check `TestScenarioCoverage` and `TestGoCaseTestsExist` (design D1).
- [x] 1.2 Add reference-backed cases for member visibility, multiple links and two actions under `testdata/conformance/cases/output-formats/`. Run `make reference` and regenerate `TestGenerateUpstream` with `-tags upstreamgen` in sequencediagram, classdiagram and activitydiagram3. Verify existing reference bytes remain unchanged (design D1).
- [ ] 1.3 Port the grid, UGraphicTxt and activity export. Compare `start`, `:Read input;`, `stop` with the reference including leading blank rows and spaces. Port the class maker and solver and compare the connected Order and Customer boxes with the reference (design D1).

## 2. Enable only the requested formats

- [ ] 2.1 Route TXT by concrete diagram. Compare `--txt -pipe`, file mode `.atxt`, Go, HTTP and callable WASM output. Check missing named dot and cancellation on multi-class layouts. Preserve legacy activity, unrelated families and UTXT rejection with no partial files (design D2).
- [ ] 2.2 Remove both documented exceptions once their references pass. Run the parser and export tests. Update the two support cells in README and landing page with their availability, preserve historical release notes, and check `TestLandingPage` and `TestReleaseNotes` (design D2).

## 3. Integration

- [ ] 3.1 Run `make test wasm` and `make conformance REQUIRE=all GO_IN_IMAGE=1`. Require zero failures, no known differences that now pass and unchanged results for unrelated types (design D2).
- [ ] 3.2 Check `README.md` counts against `conformance-report.md` and the format table against `site/index.html`, then run `make lint` and `make provenance` (design D2).
- [ ] 3.3 With user approval, push the isolated branch, open a PR and verify the `test` and `conformance` jobs pass (design D2).
- [ ] 3.4 Run `openspec validate add-class-activity-txt --strict` and resolve any diagnostics (design D2).
