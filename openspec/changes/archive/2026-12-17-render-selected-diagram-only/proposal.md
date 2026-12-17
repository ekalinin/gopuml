# Render the selected diagram independently of later blocks

## Why

While rendering diagram 0 in the playground, a denied read of `tupadr3/puml.spm` from diagram 1 prevented the first SVG. The passing `library-api/select-diagram` case only checks which page is returned.

## What Changes

- Limit preprocessing to the prefix through the selected block. Keep preceding definitions and count every block.
- Preserve whole-document inspection, CLI behavior and the output of the selected page.

Out of scope:

- Skipping earlier definitions, changing include lookup, segmenting input in JavaScript or adding a global cache.

## Capabilities

### Modified Capabilities

- `library-api` defines which resources a single selection may read.

## Impact

- **Code:** `plantuml.go`, `internal/engine` and the browser tests.
- **Conformance:** Extend the selected-page and include tests with observable reads. No reference image changes.
- **Compatibility:** The same selection rules apply in Go, HTTP rendering and both WASM builds.
