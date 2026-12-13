## MODIFIED Requirements

### Requirement: Typed errors

Go callers SHALL distinguish syntax (line and message), missing diagram, unsupported type or format, missing named dot, external or built-in layout timeout or failure, denied access and decode errors via `errors.Is` or `errors.As`. Return syntax images when enabled. Direct DOT crash images SHALL carry the corresponding layout error. Denied includes SHALL match `ErrAccessDenied` and retain their safe syntax details. Allowed missing files SHALL NOT match it.

#### Scenario: Syntax error details

- **WHEN** a Go program renders source with a syntax error on a line
- **THEN** the returned error is a syntax error value exposing that line number and the message, and the error image bytes are returned

#### Scenario: Missing Graphviz

- **WHEN** a Go program renders a class diagram with `class A`, `class B` and `A --> B`, and the `dot` path option names a file that does not exist
- **THEN** the returned error matches the Graphviz-not-found error
- **AND** rendering `@startdot`, `digraph G {`, `a -> b`, `}`, `@enddot` as PNG with that missing path also returns `ErrGraphvizNotFound` and the installation error image
