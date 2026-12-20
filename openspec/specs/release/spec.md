# release Specification

## Purpose

Publishes tagged releases of gopuml with prebuilt CLI and WASM artifacts, release notes, and a reproducible comparison with upstream PlantUML.

## Requirements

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

### Requirement: Version of a release build

The CLI of a release build SHALL report the tag of the release as its version.

#### Scenario: Version of v0.1.0

- **WHEN** the CLI built with the tag `v0.1.0` runs with `--version`
- **THEN** it prints `gopuml v0.1.0 (PlantUML 1.2026.9 compatible)`

### Requirement: Release gate

Only pushed `v*` release tags SHALL run the release workflow. Lint and tests SHALL succeed before publishing. PRs that change packaging or assembly inputs SHALL verify a nonpublishing snapshot, including archive checksums and contents, site assembly and a browser render from the packaged assets. The verification SHALL fail on any mismatch and SHALL have no publication or deployment permissions.

#### Scenario: Failing tests

- **WHEN** a `v*` tag is pushed on a commit whose tests fail
- **THEN** the workflow fails before publishing, and no release is created
- **AND** in PR verification an invalid snapshot fails the check without publishing anything

### Requirement: Release notes

Each release SHALL have release notes in `docs/releases/<tag>.md`, used as the description of the GitHub Release. They SHALL list the supported diagram types and output formats, the types that are not supported yet, the Graphviz requirement, the conformance results, and the comparison with upstream.

#### Scenario: Notes of v0.1.0

- **WHEN** the release `v0.1.0` is published
- **THEN** its description is `docs/releases/v0.1.0.md`, which lists the supported diagram types with their formats, the conformance results and the comparison with upstream

### Requirement: Comparison with upstream

A command SHALL compare this implementation with the upstream jar on the same machine, in three columns: the upstream jar with a Graphviz `dot`, this implementation with the same `dot`, and this implementation with its built-in layout (gogv), run with no `dot` named. For each column, it SHALL measure the start time, as the median time of separate processes that each render a small sequence diagram, and the rendering time, as the median time of one process that renders the curated cases of each supported diagram type. It SHALL print the results as a table with one column for each, with the machine, the Java, Go and Graphviz versions, the gogv version of the command line under test, and the number of runs.

#### Scenario: Comparison table

- **WHEN** the comparison runs with the CLI of this implementation and the upstream jar
- **THEN** it prints a table whose columns are `PlantUML 1.2026.9 (Java)`, `gopuml (dot)` and `gopuml (gogv)`, with the start time and the rendering time of each supported diagram type in each column, and the environment of the run, which names the gogv version of the CLI

#### Scenario: Layout of each column

- **WHEN** the comparison runs with `-dot` naming a Graphviz `dot`, while `GRAPHVIZ_DOT` names another `dot` in its environment
- **THEN** the upstream jar and the CLI of the `gopuml (dot)` column run with `GRAPHVIZ_DOT` set to the `dot` of `-dot`, and the CLI of the `gopuml (gogv)` column runs without `GRAPHVIZ_DOT`
