# Render class and new activity diagrams as TXT

## Why

Closes issue #106. `diagram-source/class-detected` and `diagram-source/activity-detected` both have committed PlantUML MIT 1.2026.9 text references, but gopuml rejects TXT before either exporter runs.

## What Changes

- Render class diagrams through upstream's character-grid boxes and links, and new activity diagrams through positioned text.
- Return matching TXT in pipe and file mode and through the shared API. Remove the two exceptions after full verification.

Out of scope:

- UTXT for these types, legacy activity TXT, other graph families, XMI or new dependencies.

## Capabilities

### Modified Capabilities

- `output-formats` adds ASCII output for the two families and keeps errors for unsupported combinations.
- `legacy-activity-diagram` retains the existing rejection independently of new syntax.

## Impact

- **Code:** `internal/engine`, `internal/classdiagram`, `internal/activitydiagram3`, text drawing and export.
- **Conformance:** Reuse both existing TXT references and replace the obsolete rejection test. Regenerate the three parser dumps when changing UML cases.
- **Compatibility:** The two supported TXT requests now succeed. Keep the historical release notes accurate and label TXT-only support explicitly in current tables.
