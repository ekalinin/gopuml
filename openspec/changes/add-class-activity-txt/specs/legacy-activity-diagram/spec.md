## MODIFIED Requirements

### Requirement: Legacy activity output formats

Legacy activity diagrams SHALL render to SVG and PNG. Legacy activity TXT and UTXT requests SHALL report unsupported output for activity diagrams regardless of support for the new syntax.

#### Scenario: TXT for a legacy activity diagram

- **WHEN** a legacy activity diagram is rendered as TXT
- **THEN** the system reports that TXT output is not supported for activity diagrams and produces no output file
