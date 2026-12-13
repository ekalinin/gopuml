# Design

## Context

SourceStringReader and BlockUmlBuilder correspond to `gopuml.Render`, `Inspect` and `engine.Parse`. `core.BuildBlocks` already gives the ordered raw blocks and their count. `tim.BlockDefinitions` indexes preprocessed earlier lines. The playground rejects the whole operation if an asset read fails.

## Goals / Non-Goals

Preserve PlantUML 1.2026.9 ordering, original locations and page selection. Limit work only for single-block consumers. The Java CLI reader and `!include file!N` behavior require no port.

## Decisions

### D1. Use the existing source reader once

Share block extraction, preprocessing and result conversion between full and selected paths. Validate the requested index using the raw block count. Retain the exact count for `Result.Diagrams`. For selection, preprocess through the requested index in order, adding definitions as today. Only instantiate the selected diagram. Keep the full path for Inspect, CLI and HTTP check.

Alternative: Splitting on start markers in the caller mishandles comments, YAML headers, paused content and original line numbers.

### D2. Measure actual resource access

Observe a supplied file system and the playground's request log. Preserve the reader's failure handling for a required channel. Compare the selected page with full inspection followed by `Block.Render`, including syntax line, metadata and total counts where applicable.

Alternative: Ignoring failed channels in JavaScript could allow incomplete diagrams and still transfers unwanted data.

## Risks / Trade-offs

Earlier blocks may still cost work. Check first and last selection separately. Do not promise constant-time selection because extraction still visits the full input.

## Selection benchmark

`BenchmarkRenderSelectDiagram` repeats the same three-line sequence diagram
(`Alice -> Bob : hello`) and renders one SVG. The baseline uses the renderer
from `06ec14d` with the same benchmark as the updated version. Six rounds on
an Apple M3 Pro (darwin/arm64, Go 1.26.0) alternated which version ran first.
Each run warmed up before timing, with `-cpu=1 -benchtime=500ms -benchmem`.
The table gives medians per render, rounding bytes and allocations to whole
numbers.

| Blocks | Selection | ms/op before | ms/op after | B/op before | B/op after | allocs/op before | allocs/op after |
|---:|:---|---:|---:|---:|---:|---:|---:|
| 1 | first | 0.590 | 0.511 | 503877 | 503869 | 7701 | 7700 |
| 1 | last | 0.506 | 0.512 | 503874 | 503867 | 7701 | 7700 |
| 10 | first | 2.123 | 0.570 | 2254299 | 508155 | 30003 | 7791 |
| 10 | last | 2.371 | 2.010 | 2254299 | 2128657 | 30003 | 28786 |
| 100 | first | 16.791 | 0.652 | 19757181 | 551123 | 252968 | 8694 |
| 100 | last | 18.095 | 14.279 | 19757312 | 18486804 | 252978 | 239684 |
| 1000 | first | 181.835 | 1.518 | 194750979 | 976959 | 2482395 | 17698 |
| 1000 | last | 172.844 | 134.241 | 194751088 | 180917750 | 2482405 | 2347545 |

The one-block rows measure the same operation twice and illustrate timing
variation. Selecting the first of 1000 blocks still scans the whole source
to count blocks. Selecting the last must also preprocess all earlier blocks
for definitions, but skips building their diagrams.
