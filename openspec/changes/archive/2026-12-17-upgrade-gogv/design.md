# Design

## Context

PlantUML v1.2026.9 delegates a direct graph to `dot -T<format>` in `PSystemDot.exportDiagramNow`. It checks `allowDotSvg` only for SVG, uses `CounterOutputStream` to detect empty output and returns `ImageDataSimple.ok()` on success. In Go, `internal/directdot.PSystemDot.ExportDiagramContext` already performs those checks and calls `internal/svek.Layout.RenderFormat`. That method selects a named executable or `internal/dot.Gogv`. With v0.2.0 the built-in engine rejects `png`, so the normal crash path doubles as the test fixture for several APIs.

The upgrade exposes two issues in that path. `Gogv.RenderFormat` prepends warning text to the output, which corrupts PNG. The successful direct export returns `export.ImageDataOK()` with zero dimensions, which then reach Go, HTTP and WASM.

## Goals / Non-Goals

Use the released engine for graph layouts and direct PNG output through the existing interfaces. Preserve named engine selection, cancellation and real error reporting. Leave PlantUML's Smetana and other layout backends unported. This upgrade needs neither another engine nor a second PNG rasterizer.

## Decisions

### D1. Evaluate the release against the current corpus

Pin v0.5.0 without a local replacement. Compare the baseline and candidate by case and format using the same PlantUML MIT 1.2026.9 references and Graphviz 14.0.1. The current report has 990 passes, 56 known differences, 4 unsupported cases and 0 failures. The following are candidates for removal from `testdata/conformance/known-differences.yaml`.

| Issue | Case prefix | Cases |
|---|---|---|
| gogv#28 | `chen-eer-diagram/` | `entities-relationship-and-attributes` |
| gogv#28 | `state-diagram/` | `choice-fork-join`, `history-style` |
| gogv#28 | `vega/migration/` | `ChenMovie_Test`, `ChenMovieAlias_Test`, `ChenMovieExtended_Test` |
| gogv#28 | `vega/nonreg/group2681/` | `history_style_all_forms` |
| gogv#28 | `vega/nonreg/simple/` | `A0004`, `ComponentExtraArrows_0001` |
| gogv#28 | `vega/scxml/` | `state2`, `state3` |
| gogv#28 | `vega/svg/interactive/` | `SVG0006_Svek` |
| gogv#46 | `vega/nonreg/json/` | `style-highlight-with-style-tags` |

The release check covered the first 12. The last graph matches the reference node coordinates, but its final JSON drawing still needs comparison. Remove only verified passes. Review remaining exceptions for changed symptoms, especially `dot-diagram/documentation-styles` with `shape=record`, `fillcolor=yellow` and a rounded diamond.

Alternative: Counting a closed issue or a passing DOT layout as a passing PlantUML drawing misses text, size and image comparisons.

### D2. Keep built-in PNG bytes separate from diagnostics

Use the existing `Gogv.Output` path for built-in PNG in `Gogv.RenderFormat`. It already separates warnings from data and handles panics, timeouts and cancellation. Treat a failed render, including a DOT parse failure, as a failure even if the engine wrote partial output. Preserve merged output for a named `dot` and the existing SVG warning and syntax text. The SVG profile check still runs before layout.

Alternative: Merging diagnostics for every format follows upstream's process streams but prefixes the PNG signature with text for `a -> 1b`. Keep that exception local to the built-in binary format.

### D3. Report dimensions once and preserve actual failures

Read the PNG header with `image/png.DecodeConfig` at the direct export boundary. Return the pixel dimensions through the existing image data used by `engine.Block.Render`. Write the original bytes, without re-encoding or adding metadata. Preserve opaque named-engine output even when it has no readable PNG header.

For `a -> b` the v0.5.0 engine produces an 83 by 155 PNG. Compare the decoded graph with the engine output and check the sizes exposed by each API. Use `a ->` before the closing brace to exercise a built-in PNG failure. Retain controls for empty output, missing named dot, timeout and cancellation. A cancelled caller still receives its context error.

Alternative: Propagating upstream's successful zero-sized image data would report 0 by 0 for a usable PNG, contrary to the Go result and HTTP dimension contracts.

### D4. Check both browser builds and the published page

Compare the baseline and candidate with the same Go version, build flags, browser, compression and inputs. Measure both WASM files and the elapsed time from first focus to the first SVG for an identical edit with a cold cache. The embedded Liberation outlines alone occupy 423,320 compressed bytes in gogv. Measure the actual change in each bundle. Keep previews usable without loading WASM and the DOT menu entry absent while the playground renders SVG under `SANDBOX`.

Pages serves the WASM of the gopuml release named on the page. Keep the README and site format tables in sync, qualifying PNG support by build while the published release still requires a named `dot`. Preserve release notes, historical benchmark tables and release-specific counts. Include glyph outlines and the corresponding OFL text from gogv in `NOTICE`.

Alternative: Advertising a new format unconditionally on merge would describe a capability the published gopuml v0.5.0 binary lacks.

## Risks / Trade-offs

- A layout improvement can move other diagrams or increase allocation costs. Compare every outcome, review changed examples and enforce the existing 5% allocation limits per type.
- The embedded fonts cover a subset of Unicode. Document coverage for direct DOT PNG and exercise Cyrillic labels. Other PNG renderers stay unchanged.
- Keep the version pin, behavior changes and verified exception removals together so a rollback restores the previous renderer and its expected results.
