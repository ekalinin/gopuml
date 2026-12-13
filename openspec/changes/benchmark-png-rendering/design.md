# Design

## Context

`BenchmarkRender` warms up the curated data and `tools/benchcmp` runs two binaries against the same checkout. `BenchmarkRenderSmallPNG` is separate and uses one sequence. Upstream reference generation already identifies PNG cases via the format list.

## Goals / Non-Goals

Cover all curated PNG workloads using their existing options. The Java comparison command and reference renderer stay independent of this PR benchmark.

## Decisions

### D1. Derive the two workloads from one corpus

Retain the existing SVG set and labels. Add a sub-benchmark named `<type>/png` only for PNG cases. Copy the options per input, preserve directory and filename and use the same warm-up as SVG. Check expected render outcomes outside the timed loop, including intentional error images.

Alternative: Using one small PNG as a proxy would miss diagram-specific drawing allocations.

### D2. Keep historical comparisons valid

The existing parser already keeps slash-separated suffixes. Preserve legacy SVG row keys. Compute thresholds independently and make a base-only regression in coverage visible. A newly introduced PNG series can only be compared once the base records it.

Alternative: Mixing PNG into the SVG pass changes its workload and breaks the historical baseline.

## Risks / Trade-offs

PNG work increases CI duration. Measure the job runtime and variance on sparse types before adjusting rounds. Keep the existing threshold and show sample coverage.
