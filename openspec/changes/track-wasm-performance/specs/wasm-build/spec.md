## MODIFIED Requirements

### Requirement: WebAssembly artifact

The project SHALL build a WebAssembly module from the same sources as the CLI, together with a JavaScript loader that runs in current browsers and in Node.js. PRs SHALL report raw and gzip bytes of standalone and playground bundles, cold focus-to-downloadable-SVG time and warm edit latency under comparable conditions. A plain cold playground edit SHALL transfer fewer renderer bytes than standalone under identical compression. Timing alone SHALL NOT fail CI.

#### Scenario: Build produces the module

- **WHEN** the WASM build target runs
- **THEN** it produces the `.wasm` module and its JavaScript loader
- **AND** the PR report identifies the builds, environment, compression and sample counts, with medians for `Alice -> Bob : hello`, first sprite include and its repeated edit
- **AND** browsing before editor focus requests no renderer files and the plain edit requests no external library channels
