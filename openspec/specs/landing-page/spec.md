# landing-page Specification

## Purpose

Publishes a landing page of gopuml on GitHub Pages that presents the project, compares it with upstream PlantUML, and lets visitors render diagrams in the browser with the WebAssembly module of a release.

## Requirements

### Requirement: Published landing page

The project SHALL publish a landing page at `https://ekalinin.github.io/gopuml/` as static files, without a server-side component. The content of the page other than the playground SHALL be readable without JavaScript.

#### Scenario: Visit the page

- **WHEN** a visitor opens `https://ekalinin.github.io/gopuml/`
- **THEN** the page shows the name of the project, what it is, and links to the repository and the releases

#### Scenario: JavaScript disabled

- **WHEN** a visitor opens the page with JavaScript disabled
- **THEN** every section except the playground is readable

### Requirement: Project presentation

The page SHALL describe the four forms of gopuml (a command line that replaces `java -jar plantuml.jar`, a Go library, an HTTP server, a WebAssembly module), the supported diagram types with their output formats and Graphviz requirement, the installation of the release it names (the release archives with their checksums, downloaded with the GitHub CLI or with `curl`, and `go install`), the conformance results, and the license. It SHALL link to the repository, the releases and the Go package documentation.

#### Scenario: Supported diagram types

- **WHEN** a visitor reads the supported diagram types on the page
- **THEN** they are the rows of the table of supported diagrams of the README, with the same formats and the same Graphviz requirement

#### Scenario: Installation

- **WHEN** a visitor reads the installation section
- **THEN** it names the release the page names, and shows how to download an archive with its checksums file with the GitHub CLI and with `curl`, and how to install the command line with `go install`

### Requirement: Comparison with upstream on the page

The page SHALL show the comparison of gopuml with upstream PlantUML from the notes of the release it names: every column of its table, each with its own participant and bar color, the start time and the rendering time of each supported diagram type in each column, how they are measured, the environment of the run as the notes list it (the machine, the versions and the number of runs), and that the numbers depend on the machine.

#### Scenario: Comparison of v0.1.0

- **WHEN** the page names the release `v0.1.0`
- **THEN** its comparison table has the values of the table in `docs/releases/v0.1.0.md`, with the environment of that run

#### Scenario: Comparison with three columns

- **WHEN** the notes of the release the page names have a comparison table with the columns `PlantUML 1.2026.9 (Java)`, `gopuml (dot)` and `gopuml (gogv)`
- **THEN** the page shows the three columns with the values of that table, and the tests of the repository fail when one of the columns is missing on the page

### Requirement: Consistency with the release

The page SHALL name exactly one release, the same release as the installation section of the README, and that release SHALL have notes in `docs/releases/<tag>.md`. The tests of the repository SHALL fail when the page names another release than the README, or when its comparison table differs from the table in the notes of that release.

#### Scenario: Page behind the README

- **WHEN** the README names `v0.2.0` and the page still names `v0.1.0`
- **THEN** the tests of the repository fail

#### Scenario: Comparison out of date

- **WHEN** a value of the comparison table on the page differs from the table in the notes of the release it names
- **THEN** the tests of the repository fail

### Requirement: Playground

The playground SHALL show each selected example's source and downloadable SVG. It SHALL render edits in the browser with the named release's WASM, show pending state, identify supported types, show error details and line for invalid source and offer only a matching successful download. Each browser library read SHALL have a deadline covering its body. Failed reads SHALL allow retry on the next edit. A newer edit SHALL be able to interrupt a stalled read before its deadline.

#### Scenario: Sequence diagram

- **WHEN** a visitor focuses the source editor and types `@startuml`, `Alice -> Bob : hello` and `@enduml` while the module is loading
- **THEN** editing stays available and the playground indicates that the current source is awaiting a render
- **AND** when the module is ready, it renders the latest text without another keystroke and shows the sequence diagram with the message `hello`
- **AND** on a release with a playground bundle, this edit fetches no external standard-library data and transfers fewer renderer bytes than the same cold edit with the standalone bundle under identical compression

#### Scenario: Syntax error

- **WHEN** the source has a syntax error on its third line
- **THEN** the playground shows the error message with line 3, together with the error image
- **AND** downloading the previous successful SVG is unavailable

#### Scenario: Graph-based diagram

- **WHEN** a visitor types `@startuml`, `class A`, `class B`, `A --> B` and `@enduml` in the editor
- **THEN** the playground shows the rendered class diagram as SVG, with `B` below `A` and an arrow from `A` to `B`

#### Scenario: Example diagram

- **WHEN** a visitor opens the playground or selects an example from the menu
- **THEN** the editor shows the example source and its matching SVG is available to view and download without waiting for WASM
- **AND** if an earlier edit finishes rendering after the selection, the displayed example and its download still match the selected source
- **AND** if a newer edit supersedes a pending library render, only the latest source may publish a result or error, and it renders without another keystroke once the pending work settles
- **AND** selecting a bundled example during an earlier library download immediately restores its static SVG and download, and a late success or failure cannot change its image, link or status

#### Scenario: Download

- **WHEN** a visitor changes the displayed source from `Alice -> Bob : hello` to `Alice -> Bob : goodbye`
- **THEN** downloading the old result is unavailable from the moment of the edit, including while a render is pending
- **AND** after the latest source renders successfully, the download saves the displayed SVG containing `goodbye`
- **AND** if the visitor next adds `!include <tupadr3/font-awesome/server>` and the required source or sprite asset fails to load, the editor reports a library download error, keeps the source and offers no partial SVG or download
- **AND** after the connection recovers, the next edit using the same include retries the failed asset in the same tab and offers the complete matching SVG
- **AND** if a library response never completes, its timeout restores editing progress and offers no partial download
- **AND** if the user has already replaced that edit with `Alice -> Bob : plain`, the editor cancels the stalled read before its deadline and offers the matching plain SVG without showing a stale error or needing another keystroke

### Requirement: Examples for browser-renderable diagram types

The playground SHALL offer at least one example for each diagram type the named release can draw as SVG in the browser. Each example SHALL have a static SVG rendered from its menu source by the same WASM module the assembled site serves. Viewing or downloading a selection SHALL require only the selected example's SVG.

#### Scenario: Choose an example by diagram type

- **WHEN** a visitor opens the example menu
- **THEN** it offers sequence, class, object, use case, component, deployment, ArchiMate, state, activity (both syntaxes), packet, Gantt, mind map, WBS, timing, Salt, Chen EER, JSON, YAML and HCL examples
- **AND** selecting any of them fills the editor with its source and displays its pre-rendered SVG, byte-identical to rendering that source with the site's module and downloadable as `diagram.svg`
- **AND** the menu omits DOT while the browser profile shows a suppressed-feature notice for `@startdot`

### Requirement: Loading of the module

The playground SHALL start loading the live renderer once per page, on first focus in the source editor by pointer or keyboard. Displaying, selecting and downloading examples SHALL work before that focus. With a playground bundle, live edits SHALL fetch only library data they use and reuse successful downloads within the page. While loading, the playground SHALL report its status. A failed load SHALL preserve the editor text, access to example previews and the rest of the page.

#### Scenario: Reading the top of the page

- **WHEN** a visitor reads the top of the page, scrolls the playground into view, focuses the example menu, selects examples or downloads their SVGs without focusing the source editor
- **THEN** the browser requests no WASM module, renderer loader or library data
- **AND** clicking or tabbing into the source editor starts loading the renderer, and returning focus to the editor reuses the same load

#### Scenario: Module not available

- **WHEN** the module request fails after the editor receives focus
- **THEN** the playground reports the loading error, keeps the current editor text, and leaves other sections usable
- **AND** a visitor can still select, view and download a bundled example, while an unrendered edit has no download

### Requirement: Deployment

The Pages workflow SHALL use the named release's playground archive when listed in its checksums, and its standalone WASM archive for older releases. It SHALL verify the selected archive's SHA-256 and deploy only a complete site. It SHALL run on a push to `main` that changes the page or workflow, after a successful release workflow, and by hand. An unpublished release SHALL produce a notice and a successful skip.

#### Scenario: Change of the page

- **WHEN** a commit that changes the page is pushed to `main`, and the release the page names is published
- **THEN** the site is deployed with that commit's page and that release's WebAssembly module
- **AND** a release listing the playground archive serves its module and matching library files under the project path. An older release such as `v0.5.0` serves its verified standalone module

#### Scenario: Checksum mismatch

- **WHEN** the SHA-256 of the downloaded WASM archive differs from the checksums file of the release
- **THEN** the workflow fails and the published site does not change
- **AND** a listed playground archive that is missing or lacks a required library file also fails assembly without substituting another archive

#### Scenario: Release not published yet

- **WHEN** a commit that makes the page name `v0.2.0` is pushed to `main` before the release `v0.2.0` is published
- **THEN** the workflow deploys nothing and succeeds with a notice, and the site is deployed after the release workflow of `v0.2.0` succeeds

### Requirement: Local preview

A build target SHALL assemble the same site locally from the sources of the page and a local WebAssembly build, without publishing anything, so that it can be served by any static file server.

#### Scenario: Preview

- **WHEN** the target runs and its output directory is served by a static file server
- **THEN** the page and its playground work as on GitHub Pages, with the local WebAssembly build

### Requirement: License files of the module

The site SHALL serve the `LICENSE` and `NOTICE` of the repository next to the WebAssembly module, as `wasm/LICENSE` and `wasm/NOTICE`, both in the deployed site and in the local preview. A push to `main` that changes them SHALL deploy the site again.

#### Scenario: License files on the site

- **WHEN** the site is assembled with the WASM archive of a release or with a local WebAssembly build
- **THEN** its `wasm` directory contains `LICENSE` and `NOTICE`, identical to those of the repository

#### Scenario: Change of the notices

- **WHEN** a commit that changes `NOTICE` is pushed to `main`
- **THEN** the site is deployed again, with that `NOTICE` in its `wasm` directory
