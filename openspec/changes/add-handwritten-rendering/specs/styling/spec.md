## ADDED Requirements

### Requirement: Handwritten drawing

The system SHALL draw the rough outlines of PlantUML MIT v1.2026.9 in SVG
and PNG when either the handwritten option or the handwritten skin parameter
is true. Text SHALL remain legible and unchanged. When both settings are off,
the system SHALL keep ordinary outlines.

#### Scenario: Handwritten option

- **WHEN** a sequence diagram contains `!option handwritten true` and `A -> B`
- **THEN** the participant boxes and message are drawn with handwritten outlines and no deprecation warning

#### Scenario: Deprecated handwritten skin parameter

- **WHEN** a sequence diagram contains `skinparam handwritten true` and `A -> B : hello`
- **THEN** the handwritten diagram includes the message `hello` and the warning `'skinparam handwritten' is deprecated: write '!option handwritten true' instead` above it

#### Scenario: Handwritten data boxes

- **WHEN** a JSON diagram contains `skinparam handwritten true` and `{"key":"value"}`
- **THEN** the data box has handwritten outlines and shows `key` and `value` without a deprecation warning, as upstream does
