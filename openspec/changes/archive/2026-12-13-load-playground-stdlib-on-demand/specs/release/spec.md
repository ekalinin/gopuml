## MODIFIED Requirements

### Requirement: Release artifacts

Pushing a `vMAJOR.MINOR.PATCH` tag SHALL publish a GitHub Release with six CLI archives (cgo-free `plantuml` for Linux, macOS and Windows on amd64 and arm64), the standalone WASM archive, a separate playground archive with its module and library assets, and SHA-256 checksums for every archive. Each archive SHALL contain `LICENSE` and `NOTICE`. CLI archives SHALL also contain `README.md`. A local snapshot SHALL produce the same artifacts without publishing.

#### Scenario: Release of a tag

- **WHEN** a release tag is pushed
- **THEN** the GitHub Release for that tag publishes the six CLI archives, the standalone WASM archive and their checksums, as in `v0.1.0`
- **AND** a tag built with playground support also publishes the playground archive and its checksum

#### Scenario: License files of the WASM archive

- **WHEN** the archives of a release are built
- **THEN** the WASM archive contains `plantuml.wasm`, `wasm_exec.js`, `plantuml.mjs`, `LICENSE` and `NOTICE`
- **AND** the standalone archive resolves standard-library includes with the three module files above and no external library directory
- **AND** the separate playground archive contains its matching WASM, runtime, loader, all catalogued external library assets, `LICENSE` and `NOTICE`. Its checksum is listed alongside the standalone archive's
