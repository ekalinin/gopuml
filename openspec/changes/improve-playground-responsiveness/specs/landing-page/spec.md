## MODIFIED Requirements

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
