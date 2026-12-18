# library-api Specification

## Purpose

Provides an importable Go API to render PlantUML source to images and text, inspect diagrams and handle errors, so that Go programs can embed the renderer without running a separate process.

## Requirements

### Requirement: Render source

The library SHALL render the selected diagram and page by index, defaulting to the first of each. It SHALL return the requested format bytes, dimensions, description, page count and total document block count. Selection SHALL retain earlier definitions and skip includes in later blocks even if unavailable. Full inspection SHALL examine every block.

#### Scenario: Render to SVG

- **WHEN** a Go program renders `@startuml`, `Alice -> Bob`, `@enduml` to SVG
- **THEN** it receives a well-formed SVG document and the diagram width and height

#### Scenario: Select the second diagram

- **WHEN** a Go program renders source that contains two blocks and selects diagram index 1
- **THEN** it receives the output of the second block
- **AND** with `@startdef(id=d)`, `A -> B : def`, `@enddef` followed by `@startuml`, `!includedef d`, `@enduml` and then a block requiring `!include <tupadr3/font-awesome/server>`, index 1 draws `def`, counts three blocks and performs no read of that library

### Requirement: Render options

The library SHALL accept, per call:

- output format, metadata on or off, error images on or off
- preprocessor definitions, include paths, config lines, theme, dark mode
- security profile, Graphviz `dot` path and timeout
- a base directory or a file system abstraction used to resolve includes

Options SHALL apply only to that call.

#### Scenario: Includes from a supplied file system

- **WHEN** a Go program renders source that contains `!include style.iuml` and supplies an in-memory file system holding `style.iuml`
- **THEN** the include is resolved from the supplied file system and no disk access is made

### Requirement: Typed errors

Go callers SHALL distinguish syntax (line and message), missing diagram, unsupported type or format, missing named dot, external or built-in layout timeout or failure, denied access and decode errors via `errors.Is` or `errors.As`. Return syntax images when enabled. Direct DOT crash images SHALL carry the corresponding layout error. Denied includes SHALL match `ErrAccessDenied` and retain their safe syntax details. Allowed missing files SHALL NOT match it.

#### Scenario: Syntax error details

- **WHEN** a Go program renders source with a syntax error on a line
- **THEN** the returned error is a syntax error value exposing that line number and the message, and the error image bytes are returned

#### Scenario: Missing Graphviz

- **WHEN** a Go program renders a class diagram with `class A`, `class B` and `A --> B`, and the `dot` path option names a file that does not exist
- **THEN** the returned error matches the Graphviz-not-found error
- **AND** rendering `@startdot`, `digraph G {`, `a -> b`, `}`, `@enddot` as PNG with that missing path also returns `ErrGraphvizNotFound` and the installation error image

### Requirement: Diagram inspection

The library SHALL list the blocks of a source with each block's name, family, detected diagram type and syntax status, without rendering images.

#### Scenario: List blocks

- **WHEN** a Go program inspects source that contains a sequence block named `login` and a class block
- **THEN** it receives two entries: the sequence block named `login`, and the class block with no name

### Requirement: Concurrency and cancellation

Independent concurrent renders SHALL be safe and isolated. Inspection and rendering SHALL honor their own context cancellation and deadlines through preprocessing, URL includes, embedded diagrams and running layouts, including built-in layouts and named dot processes. Cancellation SHALL stop dependent work and return the context error. A later block render SHALL use its own context.

#### Scenario: Concurrent renders

- **WHEN** two goroutines render different diagrams with different themes at the same time
- **THEN** each output is identical to rendering that diagram alone

#### Scenario: Cancelled context

- **WHEN** the context of a class diagram render is cancelled while the layout runs, with or without a named `dot`
- **THEN** the layout is stopped, a named `dot` process with it, and the render returns the context error
- **AND** if cancellation occurs instead during a pending URL include or nested layout, that operation stops and the caller receives the context error without a substitute syntax or graph failure
- **AND** ending an already completed inspection's context does not prevent a later render with a fresh context

### Requirement: Encoding helpers

The library SHALL expose the url-encoding functions to encode source to PlantUML's URL text format and decode it back.

#### Scenario: Encode and decode

- **WHEN** a Go program encodes a source and decodes the result
- **THEN** it gets back the original source
