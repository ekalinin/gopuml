## MODIFIED Requirements

### Requirement: Playground

The playground SHALL show the source and downloadable SVG of the selected example. It SHALL render edits in the browser with the WASM module of the release named on the page. It SHALL indicate when the current source is awaiting a result and offer a download only for a successful SVG matching that source. It SHALL identify the diagram types the browser supports and show the error message and line for invalid source.

#### Scenario: Sequence diagram

- **WHEN** a visitor focuses the source editor and types `@startuml`, `Alice -> Bob : hello` and `@enduml` while the module is loading
- **THEN** editing stays available and the playground indicates that the current source is awaiting a render
- **AND** when the module is ready, it renders the latest text without another keystroke and shows the sequence diagram with the message `hello`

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

#### Scenario: Download

- **WHEN** a visitor changes the displayed source from `Alice -> Bob : hello` to `Alice -> Bob : goodbye`
- **THEN** downloading the old result is unavailable from the moment of the edit, including while a render is pending
- **AND** after the latest source renders successfully, the download saves the displayed SVG containing `goodbye`

### Requirement: Examples for browser-renderable diagram types

The playground SHALL offer at least one example for each diagram type the named release can draw as SVG in the browser. Each example SHALL have a static SVG rendered from its menu source by the same WASM module the assembled site serves. Viewing or downloading a selection SHALL require only the selected example's SVG.

#### Scenario: Choose an example by diagram type

- **WHEN** a visitor opens the example menu
- **THEN** it offers sequence, class, object, use case, component, deployment, ArchiMate, state, activity (both syntaxes), packet, Gantt, mind map, WBS, timing, Salt, Chen EER, JSON, YAML and HCL examples
- **AND** selecting any of them fills the editor with its source and displays its pre-rendered SVG, byte-identical to rendering that source with the site's module and downloadable as `diagram.svg`
- **AND** the menu omits DOT while the browser profile shows a suppressed-feature notice for `@startdot`

### Requirement: Loading of the module

The playground SHALL start loading the live renderer once per page, on first focus in the source editor by pointer or keyboard. Displaying, selecting and downloading examples SHALL work before that focus. While loading, the playground SHALL report its status. A failed load SHALL preserve the editor text, access to example previews and the rest of the page.

#### Scenario: Reading the top of the page

- **WHEN** a visitor reads the top of the page, scrolls the playground into view, focuses the example menu, selects examples or downloads their SVGs without focusing the source editor
- **THEN** the browser requests no WASM module or renderer loader
- **AND** clicking or tabbing into the source editor starts loading the renderer, and returning focus to the editor reuses the same load

#### Scenario: Module not available

- **WHEN** the module request fails after the editor receives focus
- **THEN** the playground reports the loading error, keeps the current editor text, and leaves other sections usable
- **AND** a visitor can still select, view and download a bundled example, while an unrendered edit has no download
