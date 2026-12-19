# Design

## Context

PlantUML MIT 1.2026.9 provides reference output. The Go harness owns `Runner.markKnown`, `CaseResult.Status` and `Summary.Rate`. The deferred ID lookup currently applies even to failed reads. The report shows 100% acceptance for 49 passing and 26 known state cases.

## Goals / Non-Goals

Retain the pinned upstream contract and distinguish regressions from documented deltas. No Java comparator or runtime behavior changes.

## Decisions

### D1. Classify individual findings

Attach stable comparison kinds where comparisons run. Match each discrepancy against its case, format and allowed kind. Record exact unsupported-output exceptions for current TXT rejection and the handwritten export gap based on the observed outcome. Preserve typed causes through collection. A missing reference, unexpected crash or unclassified failure is always fatal. Avoid blanket missing-output permissions. Migrate the entire YAML list in the same change, with validation for duplicates and unknown kinds.

Alternative: Matching formatted English messages couples decisions to wording, metric values and machine paths.

### D2. Evaluate coverage before declaring an exception stale

Track which comparisons ran. Require removal of resolved entries in the full Go CI run and report IDs that no longer exist. Never infer resolution from skipped PNG, absent rasterization, a filtered group or the Java self-check. Keep separate per-format counts for mixed results. Preserve the report before failing the test.

Alternative: Failing every known pass in a partial run would flag a PNG-only exception during SVG checks.

## Risks / Trade-offs

Size failure currently short-circuits SSIM. Track unexecuted checks explicitly, and review changes in failure kind. Calibrate on the pinned full corpus and preserve independent threshold checks.
