## MODIFIED Requirements

### Requirement: Render source

The library SHALL render the selected diagram and page by index, defaulting to the first of each. It SHALL return the requested format bytes, dimensions, description, page count and total document block count. Selection SHALL retain earlier definitions and skip includes in later blocks even if unavailable. Full inspection SHALL examine every block.

#### Scenario: Render to SVG

- **WHEN** a Go program renders `@startuml`, `Alice -> Bob`, `@enduml` to SVG
- **THEN** it receives a well-formed SVG document and the diagram width and height

#### Scenario: Select the second diagram

- **WHEN** a Go program renders source that contains two blocks and selects diagram index 1
- **THEN** it receives the output of the second block
- **AND** with `@startdef(id=d)`, `A -> B : def`, `@enddef` followed by `@startuml`, `!includedef d`, `@enduml` and then a block requiring `!include <tupadr3/font-awesome/server>`, index 1 draws `def`, counts three blocks and performs no read of that library
