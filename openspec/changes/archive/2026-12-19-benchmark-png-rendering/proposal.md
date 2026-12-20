# Compare PNG rendering in pull requests

## Why

Closes issue #100. `render-performance/one-result-per-type` covers SVG, while the local small PNG benchmark leaves PNG allocation regressions outside the PR comparison.

## What Changes

- Measure PNG separately for every curated type with PNG fixtures and retain all current SVG workloads.
- Compare medians per type and format and apply the existing allocation gate independently.

Out of scope:

- A hard latency gate, rasterizer changes or changing which cases request PNG.

## Capabilities

### Modified Capabilities

- `render-performance` extends the benchmark, comparison table and allocation checks to type and format pairs.

## Impact

- **Code:** `render_test.go` and `tools/benchcmp` plus their workflow tests.
- **Conformance:** Keep existing scenario IDs and verify the benchmark against the current corpus.
- **Compatibility:** Retain SVG history and publish new PNG rows without fabricated base values.
