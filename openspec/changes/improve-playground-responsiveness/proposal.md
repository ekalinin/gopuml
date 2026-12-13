# Keep the playground responsive during library reads

## Why

The delayed-read cases behind `landing-page/playground` eventually release the response. A read that never completes currently holds the serial render queue, including a later plain edit.

## What Changes

- Bound stalled browser library reads, recover on a subsequent edit and display only the current source's result.
- Measure input delays during CPU-heavy rendering before deciding whether to move work into a worker.

Out of scope:

- Shipping a worker without evidence, changing the standalone loader, altering PlantUML syntax or adding a server.

## Capabilities

### Modified Capabilities

- `landing-page` bounds the wait for an external library and defines recovery for superseded edits.

## Impact

- **Code:** `cmd/plantuml-wasm/playground.mjs`, `site/page.mjs` and the Chrome suite.
- **Conformance:** Extend delayed-read and retry checks. Use the pending `load-playground-stdlib-on-demand` playground delta as the baseline.
- **Compatibility:** Keep immediate static previews, serial render ownership, existing module loading and offline standalone support.
