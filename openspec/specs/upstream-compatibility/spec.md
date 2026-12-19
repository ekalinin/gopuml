# upstream-compatibility Specification

## Purpose

Defines what "compatible with PlantUML" means for this implementation: the pinned upstream version, the reference renders, the conformance corpus, the pass criteria, and when a diagram type may be declared supported.

## Requirements

### Requirement: Pinned upstream reference

Compatibility SHALL be measured against PlantUML v1.2026.9 in its MIT variant, run in a pinned container image with a pinned Java runtime, Graphviz version and font set. References SHALL be generated with upstream's time-based error-image decorations disabled, and SHALL be regenerated only when the pinned versions change.

#### Scenario: Reproducible references

- **WHEN** the reference renders are generated twice from the same corpus with the same container image
- **THEN** both runs produce identical reference files

### Requirement: Conformance corpus

The conformance corpus SHALL contain the `.puml` inputs from upstream's Vega test suite at v1.2026.9, with the zip archives these inputs import, plus curated cases for every requirement scenario of the diagram type, preprocessor, styling and output-format capabilities. Each case SHALL record its diagram family and type. A curated case MAY name a security profile with one of upstream's profile names; upstream renders its reference and this implementation renders the case in that profile. A case that names no profile SHALL be rendered in upstream's default profile, `LEGACY`.

#### Scenario: Corpus coverage

- **WHEN** the conformance suite runs
- **THEN** every corpus case is either executed or reported as belonging to a diagram type that is not supported yet

#### Scenario: Case rendered in a security profile

- **WHEN** a curated case names the profile `INTERNET_WITH_DOTSVG` and the references and the outputs of this implementation are rendered
- **THEN** upstream renders the reference of the case with `PLANTUML_SECURITY_PROFILE` set to `INTERNET_WITH_DOTSVG`, this implementation renders the case in that profile, and the cases that name no profile are rendered in `LEGACY` by both

### Requirement: Visual parity criteria

A corpus case SHALL pass when all of the following hold against its reference render:

- Both implementations agree on success or failure. For failures, they report the same error line.
- The SVG output contains the same text strings as the reference, in any order. Version strings of the two implementations are excluded.
- The output width and height are each within 5% of the reference.
- The rasterized output has a structural similarity (SSIM, grayscale) of at least 0.90 against the rasterized reference at the reference size.

The thresholds SHALL only be tightened over time, never loosened.

#### Scenario: Passing case

- **WHEN** a sequence diagram case renders with the same texts, a size within 5% and SSIM 0.96 against its reference
- **THEN** the case passes

#### Scenario: Missing text fails

- **WHEN** a case's SVG output lacks a message label that the reference contains
- **THEN** the case fails regardless of its similarity score

### Requirement: Text output parity

For TXT, UTXT and PREPROC outputs, a case SHALL pass only when the output is identical to the reference text, apart from trailing whitespace at line ends.

#### Scenario: ASCII art matches

- **WHEN** a sequence diagram case is rendered as TXT
- **THEN** the output equals the upstream TXT reference line by line, ignoring trailing spaces

### Requirement: CLI and server behavior parity

The conformance suite SHALL also run CLI cases (exit codes, output file names, pipe mode, syntax check output) and HTTP cases (status codes, headers, endpoint bodies) against the upstream CLI and built-in server in the reference container, and against the pinned plantuml-server image for routes only plantuml-server provides. It SHALL compare observable results for the flags and endpoints this change supports.

#### Scenario: Exit code parity

- **WHEN** the CLI case for a missing input file runs against both implementations
- **THEN** both exit with status 50

### Requirement: Declaring a diagram type supported

Every supported type, format or engine SHALL pass or have justified exceptions scoped to case, format and comparison kind. Reports SHALL show counts and both rates by group and format. For supported cases, parity counts matches and acceptance counts matches plus permitted differences. Show unsupported counts separately and use N/A if none are supported.

#### Scenario: Known difference

- **WHEN** a class case that uses `!pragma layout smetana` fails because the Smetana layout is not ported, and it is listed in the known-differences file with that reason
- **THEN** the class type can still be declared supported, and the report lists the case as a known difference
- **AND** a different failure in the same example, such as a missing SVG label under a geometry allowance, fails the run

### Requirement: Continuous conformance

Every PR and main push SHALL run all groups on linux/amd64 inside the pinned reference container with built-in gogv unless a case names dot. Keep the reference Graphviz pinned. Uncovered failures, unexpected crashes, missing references, obsolete exceptions on complete comparisons and changed regenerated committed references SHALL fail CI. Always publish the report, including on failure.

#### Scenario: Regression fails the run

- **WHEN** a pull request changes the implementation so that a sequence case no longer matches its reference
- **THEN** the conformance run of the pull request fails and names the case

#### Scenario: Drawing an unsupported type fails the run

- **WHEN** a change makes a diagram type that is not supported yet produce a drawing instead of the "not supported yet" error
- **THEN** the conformance run fails

#### Scenario: Known differences do not fail the run

- **WHEN** each failure matches a documented case, format and comparison kind and all entries still apply
- **THEN** the conformance run passes, and the report lists those cases as known differences
- **AND** a subsequent complete comparison that resolves an entry fails until that obsolete exception is removed

#### Scenario: Stale committed reference fails the run

- **WHEN** the run renders the references and a committed curated reference differs from the new render
- **THEN** the conformance run fails and names the differing reference files

#### Scenario: Report published on failure

- **WHEN** the conformance run fails
- **THEN** the conformance report of that run is still available from the run

#### Scenario: Graph cases laid out by the built-in engine

- **WHEN** the run renders the class case `graph-layout/class-layout` with this implementation in the reference container, whose environment sets `GRAPHVIZ_DOT`
- **THEN** this implementation lays the case out with the built-in engine, and the container's `dot` runs only for the reference
