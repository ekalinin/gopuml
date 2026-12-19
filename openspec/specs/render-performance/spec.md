# render-performance Specification

## Purpose

Measures the cost of rendering the curated cases per diagram type, and compares every pull request with the commit it merges into, so that a change that makes rendering allocate more is noticed before it merges.

## Requirements

### Requirement: Render benchmark

For each diagram type, the Go benchmark SHALL render all curated cases as SVG and separately render the subset listing PNG as PNG. Omit empty subsets. Each type and format SHALL report time, bytes and allocations per complete pass with the same fixtures as conformance.

#### Scenario: One result per diagram type

- **WHEN** `go test -run '^$' -bench BenchmarkRender -benchmem .` runs in the repository
- **THEN** it prints one result for each diagram type of the curated cases, among them `sequence`, `class` and `timing`, each with `ns/op`, `B/op` and `allocs/op`
- **AND** a type with PNG cases also reports a distinct PNG row covering just those inputs

### Requirement: Comparison with a base commit

Every PR SHALL compare the checked-out commit with its merge base parent on the same machine. Build both and alternate rounds on the checked-out corpus. Show medians for `ns/op`, `B/op` and `allocs/op` and percent changes per type and format in a Markdown table in the summary and attached report, including on failure. A legacy type-only row denotes SVG. Show a new PNG row without a delta when the base has no PNG measurement.

#### Scenario: Comparison table

- **WHEN** the base gives `sequence` medians of 1000000 `ns/op`, 2000000 `B/op` and 20000 `allocs/op`, and the commit gives 900000 `ns/op`, 1000000 `B/op` and 12000 `allocs/op`
- **THEN** the row of `sequence` shows these medians with the changes `-10.0%`, `-50.0%` and `-40.0%`

#### Scenario: Type without a base result

- **WHEN** the base has no result for a diagram type, because it has no render benchmark or no case of that type
- **THEN** the table shows the results of the commit for that type without a change, and that type does not fail the comparison

#### Scenario: Pull request compared with its base

- **WHEN** a pull request is opened or updated
- **THEN** CI runs the comparison with the commit the pull request merges into as the base

#### Scenario: Table published on failure

- **WHEN** the comparison of a pull request fails
- **THEN** its table is still in the run summary and attached to the run

### Requirement: Allocation regressions fail the comparison

For each matched type and format the comparison SHALL fail and mark the row when median `B/op` or `allocs/op` rises by more than 5% relative to the base. A change only in `ns/op` SHALL NOT fail the comparison.

#### Scenario: Allocation regression

- **WHEN** the median `B/op` of `class` is 2000000 on the base and 2200000 on the commit
- **THEN** the comparison fails and the table marks `class` as a regression

#### Scenario: Slower without more allocations

- **WHEN** the median `ns/op` of `class` is 20% above that of the base, and its `B/op` and `allocs/op` are less than 5% above
- **THEN** the comparison passes and the table shows the `+20.0%` change of `ns/op`
- **AND** if only the PNG row exceeds the allocation threshold the comparison fails and marks that PNG row even when SVG improves
