## MODIFIED Requirements

### Requirement: Text output

The system SHALL render sequence diagrams as ASCII TXT (`.atxt`) and Unicode UTXT (`.utxt`) with upstream layout. Gantt task tables and WBS root and child boxes SHALL use ASCII for both. In TXT, class diagrams SHALL draw upstream boxes and links. New activity diagrams SHALL place labels on upstream's padded text grid, including blank lines and indentation, as upstream does.

#### Scenario: ASCII sequence diagram

- **WHEN** `Alice -> Bob : hello` is rendered as TXT
- **THEN** the output is plain ASCII text that shows the participants `Alice` and `Bob` and an arrow labeled `hello`

#### Scenario: ASCII gantt table

- **WHEN** a gantt diagram with `Project starts 2020-01-06` and `[Build] lasts 3 days` is rendered as TXT
- **THEN** the output is an ASCII table with the header row `Task`, `Start`, `End` and `Duration` and the row `Build`, `Jan 6`, `Jan 8` and `3 days`, as upstream's TXT output

#### Scenario: ASCII WBS diagram

- **WHEN** a WBS diagram with `* Project`, `** Planning`, `*** Scope` and `** Build` is rendered as TXT
- **THEN** the output is ASCII text with the boxes of `Project`, `Planning` and `Build`, each box 4 columns to the right of and 4 lines below the previous one, without `Scope`, as upstream's TXT output

### Requirement: Unsupported format for a diagram type

The system SHALL report unavailable formats by name and diagram type and leave no empty or partial file. Class and new activity diagrams support TXT only among the two text formats. Unsupported UTXT requests for these types SHALL retain the existing rejection.

#### Scenario: TXT for a class diagram

- **WHEN** `@startuml`, `class Order`, `Order --> Customer`, `@enduml` is rendered as TXT
- **THEN** the output shows ASCII boxes for `Order` and `Customer` joined vertically, as upstream does
- **AND** requesting UTXT for the same diagram reports the unsupported format and leaves no file
