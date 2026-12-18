# Upgrade the built-in layout engine to gogv v0.5.0

## Why

With gogv v0.2.0, the 12 cases linked to [gogv issue #28](https://github.com/ekalinin/gogv/issues/28) in `known-differences.yaml` and `vega/nonreg/json/style-highlight-with-style-tags` ([issue #46](https://github.com/ekalinin/gogv/issues/46)) miss the PlantUML reference. [gogv v0.5.0](https://github.com/ekalinin/gogv/releases/tag/v0.5.0) includes both layout fixes and a PNG renderer ([issue #33](https://github.com/ekalinin/gogv/issues/33)), so `dot-diagram/png-without-dot` can draw the graph where it currently reports a crash.

## What Changes

- Pin `github.com/ekalinin/gogv` at v0.5.0 for native and both WASM builds. Check all 13 cases against the same references and remove each exception only after it passes.
- **BREAKING** A valid `@startdot` PNG without a named `dot` becomes a successful render. The CLI exits with 0, HTTP returns 200, and Go and JavaScript return the image and its dimensions without a layout error.
- Keep warnings out of the built-in PNG bytes. Preserve SVG diagnostics, security profiles, named `dot` selection and error images for real failures.
- Measure the effect on render cost, WASM downloads and the first live edit in the playground.

Out of scope:

- Porting Smetana, adding DOT to the SVG example menu, changing reference versions or tolerances, and publishing a gopuml release.

## Capabilities

### Modified Capabilities

- `dot-diagram` defines PNG output without Graphviz and distinguishes binary output from the built-in engine's SVG diagnostics.

## Impact

- **Code:** `go.mod`, `go.sum`, `internal/dot`, `internal/directdot` and regression tests across the CLI, Go API, HTTP and WASM.
- **Runtime dependency:** The renderer remains pure Go. The new module embeds a subset of Liberation glyph outlines for PNG.
- **Conformance:** Retain the existing DOT scenario names and Go cases. Compare the full corpus and update `conformance-report.md` from the verified run.
- **Documentation:** Update `README.md`, `site/index.html` and `NOTICE`. Distinguish the current source from the binaries the page serves.
- **Compatibility:** No API signature changes. A missing explicitly named `dot` still fails. DOT SVG stays suppressed in `SANDBOX`.
