## 1. Measure the curated PNG cases

- [x] 1.1 Extend `TestRenderBenchmarkTypes` to derive expected PNG membership from case formats, including a fixture directory. Check an SVG-only case never enters the PNG set (design D1).
- [x] 1.2 Update `BenchmarkRender`, verify a sequence PNG signature and unchanged SVG options, then run `go test -run '^$' -bench '^BenchmarkRender$' -benchmem .` and check every nonempty group (design D1).

## 2. Compare per-format rows

- [x] 2.1 Test parsing `BenchmarkRender/sequence/png-8` next to a legacy SVG row. Check an unmatched PNG baseline, a 5% increase, a 6% increase and a time-only increase. Only 6% must fail (design D2).
- [ ] 2.2 Run `make bench-compare BASE=HEAD^1` on a merge checkout or use the actual PR base locally. Confirm the report and raw samples contain separate SVG and PNG rows, and document the labels, job duration and threshold (design D2).

## 3. Integration

- [ ] 3.1 Run `make test wasm`. Check that all existing scenarios still have cases (design D2).
- [ ] 3.2 Check `README.md` counts against `conformance-report.md` and the format table against `site/index.html`, then run `make lint` and `make provenance` (design D2).
- [ ] 3.3 With user approval, push the isolated branch, open a PR and verify the `test` and `conformance` jobs pass (design D2).
- [ ] 3.4 Run `openspec validate benchmark-png-rendering --strict` and resolve any diagnostics (design D2).
