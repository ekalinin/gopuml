## 1. Conformance cases first

- [x] 1.1 Extend `TestRenderSelectDiagram` with three blocks, an earlier `@startdef(id=d)` and `!includedef d`. Confirm the middle SVG contains `def` and reports three diagrams (design D1).
- [x] 1.2 Use a counting host FS and `!include later.iuml` in the suffix. Confirm zero suffix opens for selection, a read for full inspection, and unchanged page 2 and out-of-range results (design D1).
- [x] 1.3 Factor the prefix path in `internal/engine` and route `Render` through it. Compare the selected page with `Inspect` plus `Block.Render` and run the existing CLI multiple-block tests (design D1).

## 2. Verify the playground and cost

- [x] 2.1 Extend the Chrome library tests under `/gopuml/`. Reject the sprite request, select the plain first block and require a matching downloadable SVG with zero channel requests. Select the sprite block and verify failure then retry (design D2).
- [x] 2.2 Benchmark first and last selection on the same 1, 10, 100 and 1000 block inputs before and after. Record median time, bytes and allocations, and document selection semantics alongside `Inspect` (design D2).

## 3. Integration

- [x] 3.1 Run `make test wasm` and `make conformance REQUIRE=all` (add `GO_IN_IMAGE=1` on linux/amd64 as in CI, run natively on arm64 per README). Require zero failures, no known differences that now pass and unchanged results for unrelated types (design D2).
- [x] 3.2 Check `README.md` counts against `conformance-report.md` and the format table against `site/index.html`, then run `make lint` and `make provenance` (design D2).
- [ ] 3.3 With user approval, push the isolated branch, open a PR and verify the `test` and `conformance` jobs pass (design D2).
- [x] 3.4 Run `openspec validate render-selected-diagram-only --strict` and resolve any diagnostics (design D2).
