# wasm-build Specification

## Purpose

Provides a WebAssembly build of the renderer that runs in browsers and other JavaScript hosts without a server, a JVM or Graphviz.

## Requirements

### Requirement: WebAssembly artifact

The project SHALL build a WebAssembly module from the same sources as the CLI, together with a JavaScript loader that runs in current browsers and in Node.js. PRs SHALL report raw and gzip bytes of standalone and playground bundles, cold focus-to-downloadable-SVG time and warm edit latency under comparable conditions. A plain cold playground edit SHALL transfer fewer renderer bytes than standalone under identical compression. Timing alone SHALL NOT fail CI.

#### Scenario: Build produces the module

- **WHEN** the WASM build target runs
- **THEN** it produces the `.wasm` module and its JavaScript loader
- **AND** the PR report identifies the builds, environment, compression and sample counts, with medians for `Alice -> Bob : hello`, first sprite include and its repeated edit
- **AND** browsing before editor focus requests no renderer files and the plain edit requests no external library channels

### Requirement: JavaScript rendering API

The JavaScript function SHALL accept source, format, diagram and page indexes, dark mode and metadata. It SHALL return native-identical SVG or PNG bytes, dimensions and error details. Preserve available image bytes alongside `graphviz-failed` or `graphviz-timeout` for DOT failures. Denied includes SHALL return `access-denied` with the line even when also syntax errors. A suppressed DOT SVG remains successful.

#### Scenario: Render in a browser

- **WHEN** a web page calls the render function with a sequence diagram and format `svg`
- **THEN** it receives an SVG document byte-identical to the native library's output for the same input

### Requirement: Diagram support without Graphviz

In the WASM build, every supported diagram type SHALL render fully: the diagram types with a built-in layout (sequence, activity in the new syntax, packet, gantt, mindmap, WBS, timing and salt), the graph-based diagrams (class, description, state, legacy activity and Chen EER), which the built-in layout engine (gogv) lays out as in the native build without a named `dot`, and JSON, YAML and HCL diagrams, which gogv lays out in every build. Dot diagrams SHALL render as in the native build with the `SANDBOX` security profile of the WASM build: their SVG is upstream's suppressed-feature document.

#### Scenario: Class diagram in WASM

- **WHEN** the WASM render function is called with a class diagram with `class A`, `class B` and `A --> B`, and format `svg`
- **THEN** it returns the SVG document without an error, byte-identical to the native library's output for the same input

#### Scenario: Description diagram in WASM

- **WHEN** the WASM render function is called with a deployment diagram with `node Server`, `database Orders` and `Server --> Orders`, and format `svg`
- **THEN** it returns the SVG document without an error, byte-identical to the native library's output for the same input

#### Scenario: State diagram in WASM

- **WHEN** the WASM render function is called with a state diagram with `[*] --> Idle`, `state Active {`, `[*] --> Running`, `}` and `Idle --> Active`, and format `svg`
- **THEN** it returns the SVG document without an error, byte-identical to the native library's output for the same input

#### Scenario: Legacy activity diagram in WASM

- **WHEN** the WASM render function is called with a legacy activity diagram with `(*) --> "First step"` and `"First step" --> (*)`, and format `svg`
- **THEN** it returns the SVG document without an error, byte-identical to the native library's output for the same input

#### Scenario: Chen diagram in WASM

- **WHEN** the WASM render function is called with a Chen EER diagram with `entity CUSTOMER {`, `Number <<key>>`, `}`, `relationship RENTED_TO {`, `}` and `RENTED_TO -1- CUSTOMER`, and format `svg`
- **THEN** it returns the SVG document without an error, byte-identical to the native library's output for the same input

#### Scenario: Dot diagram in WASM

- **WHEN** the WASM render function is called with a dot diagram with `digraph G {`, `a -> b` and `}`, and format `svg`
- **THEN** it returns the suppressed-feature document with the text `This feature has been suppressed`, without an error, byte-identical to the native library's output for the same input in the `SANDBOX` profile

#### Scenario: Packet diagram in WASM

- **WHEN** the WASM render function is called with a packet diagram and format `svg`
- **THEN** it returns the SVG document without an error, byte-identical to the native library's output for the same input

#### Scenario: Gantt diagram in WASM

- **WHEN** the WASM render function is called with a gantt diagram and format `svg`
- **THEN** it returns the SVG document without an error, byte-identical to the native library's output for the same input

#### Scenario: Mindmap diagram in WASM

- **WHEN** the WASM render function is called with a mindmap diagram and format `svg`
- **THEN** it returns the SVG document without an error, byte-identical to the native library's output for the same input

#### Scenario: WBS diagram in WASM

- **WHEN** the WASM render function is called with a WBS diagram and format `svg`
- **THEN** it returns the SVG document without an error, byte-identical to the native library's output for the same input

#### Scenario: Timing diagram in WASM

- **WHEN** the WASM render function is called with a timing diagram and format `svg`
- **THEN** it returns the SVG document without an error, byte-identical to the native library's output for the same input

#### Scenario: Salt diagram in WASM

- **WHEN** the WASM render function is called with a salt diagram and format `svg`
- **THEN** it returns the SVG document without an error, byte-identical to the native library's output for the same input

#### Scenario: JSON diagram in WASM

- **WHEN** the WASM render function is called with a JSON diagram with `{"a": {"b": 1}}`, and format `svg`
- **THEN** it returns the SVG document without an error, byte-identical to the native library's output for the same input

#### Scenario: YAML diagram in WASM

- **WHEN** the WASM render function is called with a YAML diagram with `a:` and `  b: 1`, and format `svg`
- **THEN** it returns the SVG document without an error, byte-identical to the native library's output for the same input

#### Scenario: HCL diagram in WASM

- **WHEN** the WASM render function is called with an HCL diagram with `a {`, `  b = "c"` and `}`, and format `svg`
- **THEN** it returns the SVG document without an error, byte-identical to the native library's output for the same input

### Requirement: Sandboxed resource access

Both WASM builds SHALL use the `SANDBOX` profile and resolve local includes only from files supplied by the host. The standalone module SHALL embed the native build's standard library and resolve its includes offline. The playground build SHALL resolve the same library from its release catalog, fetching only required data from its own site. Source text SHALL NOT select a network URL to fetch.

#### Scenario: Include supplied by the host

- **WHEN** the host passes a file named `style.iuml` in the render options and the source contains `!include style.iuml`
- **THEN** the include is resolved from the supplied file
- **AND** if that file includes a bundled library, the playground resolves that nested include as it would a direct include. Missing host files do not trigger a network lookup

#### Scenario: Standard library include

- **WHEN** the host supplies no files and the source is a sequence diagram that contains `!include <tupadr3/font-awesome/server>` and `Alice -> Bob : <$server> hi`
- **THEN** the render succeeds, and its SVG output is identical to the native build's output for the same source
- **AND** the standalone module also renders it after the network is disconnected
- **AND** on the playground, the first such render obtains only the needed library files. Changing `hi` to `goodbye` reuses them and produces the same SVG bytes as the standalone module for the edited source
