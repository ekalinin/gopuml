# Track WASM transfer and first-edit performance

## Why

`wasm-build/build-artifact` and the browser suite check behavior. The last controlled transfer measurements live in the playground design, so later PRs can add startup cost without reporting it.

## What Changes

- Publish comparable standalone and playground sizes and cold and warm browser measurements on PRs.
- Check that browsing stays free of renderer traffic and the smaller bundle retains its plain-edit transfer advantage.

Out of scope:

- New production telemetry, automatic rejection on elapsed time or a new browser runtime.

## Capabilities

### Modified Capabilities

- `wasm-build` requires reproducible size and editor-readiness evidence for both builds.

## Impact

- **Code:** `tools/site/testdata/browser`, the site build and PR workflow.
- **Conformance:** Extend the mapped build and playground checks. Retain standalone byte equality for the measured SVGs.
- **Compatibility:** Local CI resources only. Distinguish controlled compression sizes from real user network timings.
