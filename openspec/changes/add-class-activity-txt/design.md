# Design

## Context

PlantUML MIT 1.2026.9 dispatches via UgDiagram.exportTxt. CucaDiagram uses dot/CucaDiagramTxtMaker and posimo/GraphvizSolverB. `classdiagram.ExportDiagramLayout` currently rejects them. ActivityDiagram3 falls through to core/TextBlockExporter with klimt/drawing/txt/UGraphicTxt. `activitydiagram3.ExportDiagram` already uses the titled path but `internal/export` lacks that driver. Both activity syntaxes report `core.Activity`.

## Goals / Non-Goals

Match upstream ASCII output and I/O errors with existing layouts. Leave UTXT, other Cuca families and legacy activity disabled. Keep sequence's Teoz/InfinitePlan implementation intact.

## Decisions

### D1. Port the character grid and the two producers in order

Start with both existing references. Map BasicCharArea, UmlCharAreaImpl and TranslatedCharArea to the corresponding lower-case files in `internal/asciiart`. Put UGraphicTxt in `internal/klimt/txt/ugraphictxt.go` using that grid, respecting translation, descent, wave underlining and upstream's handling of non-text shapes. Wire the driver into `internal/export/textblockexporter.go` for the activity path. Map CucaDiagramTxtMaker to `internal/classdiagram/cucadiagramtxtmaker.go` and the needed posimo blocks, paths, clusters and GraphvizSolverB to `internal/posimo`, one lower-case file per class. Reuse the cancellable layout engine for multiple entities. Honor upstream's 5 by 10 pixel cells, members, invisible edges and orthogonal line segments.

Alternative: Converting final SVG to text loses the dedicated class grid and the activity label origin. A sample-specific template cannot draw different inputs.

### D2. Dispatch by the actual diagram and format

Restrict the new ATXT path in `internal/engine` to the concrete class and ActivityDiagram3 implementations. Preserve the early typed rejection for legacy activity and UTXT. Exercise CLI output, library bytes, HTTP text and the callable WASM format. Keep the same scenario identifier while replacing the obsolete rejection mapping with the curated class case.

Alternative: Enabling all `core.Activity` renderers also changes the legacy contract.

## Risks / Trade-offs

Graph engine rounding and whitespace can shift columns. Check raw bytes as well as the comparator that ignores trailing spaces. The README and site combine TXT and UTXT. Use explicit TXT-only cells, qualify the feature as unreleased until shipped and narrowly normalize the old rows for historical notes as `checkReleaseNotes` already does for prior wording.
