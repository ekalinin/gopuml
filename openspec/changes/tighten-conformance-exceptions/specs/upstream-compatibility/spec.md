## MODIFIED Requirements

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
