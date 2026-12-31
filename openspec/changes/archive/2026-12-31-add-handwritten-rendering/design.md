# Handwritten drawing

## Context

`uml.NewBase` already translates the preprocessing artifact into skin options,
but `Base.IsHandwritten` reads only the skin parameter. The Go exporter
rejects that flag. The Java exporter draws through `UGraphicHandwritten`.
`JsonDiagram` also wraps the drawing of data boxes using its own
`StyleExtractor` flag, which Go parses but ignores.

## Goals / Non-Goals

**Goals:** Match MIT 1.2026.9 geometry, warnings and reproducibility across
SVG and PNG using the existing render path.

**Non-Goals:** No new output drivers or changes to the separate text
renderers. No changes to font selection or graph placement.

## Decisions

### D1. Compare rendered output first

Add cases for the option, deprecated syntax and JSON boxes. Generate the
references and the three UML dumps. Exercise the existing Vega warning case.
Pass preprocessing options and warnings into the sequence reference test as
the engine does. Retire obsolete exceptions once the comparisons pass.

Alternative: Testing for nonempty SVG alone misses an ignored option.

### D2. Transform shapes before the output driver

Port `HandJiggle` into `internal/klimt/drawing_handjiggle.go`. Place
`UGraphicHandwritten` and the shape conversions from `ULineHand`,
`URectangleHand`, `UPolygonHand`, `UEllipseHand`, `UDotPathHand` and
`UPathHand` in `drawing_ugraphichandwritten.go`. Preserve the seed and
restart the sequence on each applied change. Delegate text and other shapes.

Combine the flags in `uml.Base` as in `TitledDiagram` and `UgDiagram`.
Install the wrapper in `export.TextBlockExporter` after the border and margin
translation. Mirror `JsonDiagram.drawU` for the independent data-box flag.

Alternative: Separate SVG and PNG effects would duplicate geometry and bypass
the upstream order of drawing operations.

## Risks / Trade-offs

A different random sequence changes the reference curves. Check the SVG
geometry and repeated renders alongside the PNG comparison. Compare a plain
diagram with an explicitly disabled option to catch leakage between blocks.
