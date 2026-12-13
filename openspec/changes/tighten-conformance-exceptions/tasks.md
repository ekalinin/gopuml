## 1. Classify exceptions

- [ ] 1.1 Capture the full pinned baseline and enumerate actual findings for each entry. Check `diagram-source/class-detected` and `vega/nonreg/warnings/skinparam_handwritten` separately from geometric mismatches (design D1).
- [ ] 1.2 Add harness tests for an allowed SVG size difference plus missing text, another format failure, missing reference and crash. Assert each additional error fails. Migrate every entry and verify no reason or tracker was lost (design D1).

## 2. Check reports and CI

- [ ] 2.1 Extend `TestCompareDiagramPreprocAndKnown` and the report tests. Check 49 passes and 26 known in 75 supported cases yield 65.3% parity and 100.0% acceptance, and an unsupported-only group shows N/A (design D2).
- [ ] 2.2 Require obsolete entries to fail the full Go run after the report is saved. Verify a filtered run skipping PNG preserves a PNG exception. Document the YAML rules and both rates (design D2).
- [ ] 2.3 Run the pinned suite before and after migration. Confirm matching actual outcomes, no unclassified exceptions and the report artifact on a simulated failure (design D2).

## 3. Integration

- [ ] 3.1 Run `make test wasm` and `make conformance REQUIRE=all GO_IN_IMAGE=1`. Require zero failures, no known differences that now pass and unchanged results for unrelated types (design D2).
- [ ] 3.2 Check `README.md` counts against `conformance-report.md` and the format table against `site/index.html`, then run `make lint` and `make provenance` (design D2).
- [ ] 3.3 With user approval, push the isolated branch, open a PR and verify the `test` and `conformance` jobs pass (design D2).
- [ ] 3.4 Run `openspec validate tighten-conformance-exceptions --strict` and resolve any diagnostics (design D2).
