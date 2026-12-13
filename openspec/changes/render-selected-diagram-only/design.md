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
