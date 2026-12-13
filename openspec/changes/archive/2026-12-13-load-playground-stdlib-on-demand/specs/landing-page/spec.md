## MODIFIED Requirements

### Requirement: Playground

The playground SHALL show the source and downloadable SVG of the selected example. It SHALL render edits in the browser with the WASM module of the release named on the page. A library download failure SHALL be retryable on the next edit. It SHALL indicate when the current source is awaiting a result and offer a download only for a successful SVG matching that source. It SHALL identify the diagram types the browser supports and show the error message and line for invalid source.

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
