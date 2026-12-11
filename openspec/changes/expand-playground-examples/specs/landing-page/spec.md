## ADDED Requirements

### Requirement: Examples for browser-renderable diagram types

The playground SHALL offer at least one selectable example of each diagram type
that the release named on the page can draw as SVG in the browser. Each example
SHALL draw the advertised diagram under the browser's security profile.

#### Scenario: Choose an example by diagram type

- **WHEN** a visitor opens the example menu
- **THEN** it offers sequence, class, object, use case, component, deployment, ArchiMate, state, activity (both syntaxes), packet, Gantt, mind map, WBS, timing, Salt, Chen EER, JSON, YAML and HCL examples
- **AND** selecting any of them fills the editor with its source and renders the corresponding diagram as a downloadable SVG
- **AND** the menu omits DOT while the browser profile shows a suppressed-feature notice for `@startdot`
