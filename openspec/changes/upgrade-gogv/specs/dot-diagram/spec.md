## MODIFIED Requirements

### Requirement: Layout engine of dot diagrams

The system SHALL use the built-in engine unless the caller or `GRAPHVIZ_DOT` names a `dot`. A named `dot` SHALL receive the source on stdin with `-T<format>` and return merged stdout and stderr, as upstream does. For SVG the built-in engine SHALL preserve Graphviz wording, prefix warnings with `Warning: ` before the document, report invalid DOT as `Error: <stdin>: <message>` and suppress warnings about unsupported features. Such messages alone SHALL NOT cause a render error.

#### Scenario: Laid out by the built-in engine

- **WHEN** no `dot` is named, the security profile is `INTERNET_WITH_DOTSVG` and a `@startdot` block contains `digraph G {`, `a -> b` and `}`
- **THEN** the SVG is the document that the built-in engine writes for `dot -Tsvg`, whose comment names gogv

#### Scenario: Laid out by the named dot

- **WHEN** `GRAPHVIZ_DOT` names a working `dot`, the security profile is `INTERNET_WITH_DOTSVG` and a `@startdot` block contains `digraph G {`, `a -> b` and `}`
- **THEN** that `dot` runs with `-Tsvg`, and the SVG is its output, unchanged

#### Scenario: Syntax error in the DOT source

- **WHEN** the security profile is `INTERNET_WITH_DOTSVG` and a `@startdot` block contains `digraph G {`, `a ->` and `}`
- **THEN** the output is the text `Error: <stdin>: syntax error in line 3 near '}'`, which is not an SVG document, and the diagram reports no error, as upstream does

#### Scenario: Graphviz warning in the output

- **WHEN** the security profile is `INTERNET_WITH_DOTSVG` and a `@startdot` block contains `digraph G {`, `a -> 1b` and `}`
- **THEN** the output starts with the line `Warning: syntax ambiguity - badly delimited number '1b' in line 2 of <stdin> splits into two tokens`, followed by the SVG document of the graph, as upstream does

#### Scenario: Feature not supported by the built-in engine

- **WHEN** no `dot` is named, the security profile is `INTERNET_WITH_DOTSVG` and a `@startdot` block contains `digraph G {`, `a [shape=record]` and `}`
- **THEN** the output is the SVG document of the built-in engine, without a warning line

### Requirement: PNG of dot diagrams

The PNG of a dot diagram SHALL be independent of the security profile and contain no added source metadata, as upstream does. A named `dot` SHALL supply its `-Tpng` output unchanged. Without a named `dot` the system SHALL render valid graphs as PNG, without adding diagnostic text to the bytes. Reported dimensions SHALL match the built-in image. Built-in PNG failures SHALL retain the crash image and layout error. Caller cancellation SHALL propagate as cancellation.

#### Scenario: PNG without Graphviz

- **WHEN** no `dot` is named and a `@startdot` block that contains `digraph G {`, `a -> b` and `}` is rendered as PNG
- **THEN** the PNG shows `a` above `b` with an arrow from `a` to `b`, and the command line writes it and exits with status 0
- **AND** the Go API and both WASM builds return the PNG and its pixel dimensions without an error, including under `SANDBOX`
- **AND** HTTP `POST /png` returns status 200, `image/png` and the same dimensions in its diagram headers
- **AND** replacing `a -> b` with `a -> 1b` still produces a decodable PNG starting at the first byte despite the warning
- **AND** replacing `a -> b` with the incomplete edge `a ->` produces the `GraphViz has crashed` image, CLI exit 200, HTTP 503 and a layout failure in Go and JavaScript

#### Scenario: PNG with the named dot

- **WHEN** `GRAPHVIZ_DOT` names a `dot` that writes PNG, and a `@startdot` block that contains `digraph G {`, `a -> b` and `}` is rendered as PNG
- **THEN** that `dot` runs with `-Tpng`, and the PNG is its output, unchanged
