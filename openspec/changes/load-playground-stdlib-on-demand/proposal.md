# Load the playground standard library on demand

## Why

Static previews already make all 22 examples available before editor focus. Editing a plain sequence diagram still downloads the embedded PlantUML library. A local Chrome prototype reduced the cold transfer from 20.49 MB to 11.78 MB and the first edited SVG from 4.37 s to 2.63 s by loading library files on demand. This is a delivery cost. The existing conformance case `wasm-build/stdlib-include` already checks the rendered output.

## What Changes

- Serve a playground WASM build that fetches the standard-library data a diagram uses and reuses it for subsequent edits. A plain diagram needs only the editor. Static browsing and downloads continue to work before focus.
- Match the standalone renderer's SVG, including for nested includes and sprites. Surface a failed asset download, allow the next edit to retry, and keep late results from replacing the current source or selection.
- Publish the playground module and its library files together in a separate, checksummed archive. Keep existing releases usable on Pages and the public WASM bundle self-contained.

Out of scope:

- New PlantUML syntax, libraries, diagram types or render formats.
- Changing the public JavaScript API, imposing new server compression settings, or publishing a release as part of this proposal.

## Capabilities

### Modified Capabilities

- `landing-page` fetches library assets on demand, handles partial failures and selects the appropriate verified release archive.
- `wasm-build` distinguishes resource access in the standalone bundle from the playground build under the same sandbox policy.
- `release` packages the playground as an additional archive in tagged and snapshot builds.

## Impact

- **Code:** The resource reader in `internal/stdlib`, WASM entry point and loader, playground, site assembly, Makefile and GoReleaser configuration.
- **Runtime dependency:** The browser and Node.js loader use static files from the same build. GitHub Pages remains the host.
- **Conformance:** Extend the existing release, WASM include and landing-page tests, including the Chrome job. Successful renders must match the standalone build byte for byte.
- **Documentation:** Describe the first library download on the landing page and distinguish the two WASM artifacts in the README.
