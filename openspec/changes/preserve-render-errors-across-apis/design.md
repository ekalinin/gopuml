# Preserve the cause of a failed render

## Context

PlantUML MIT 1.2026.9 PSystemDot and FileImageData map to `internal/directdot.PSystemDot` and the status passed through `internal/engine.ImageData`. The public `Block.Render` translates dot errors but the direct exporter loses the cause. SFile and SURL map to `internal/tim` file access, which currently collapses denied and unavailable resources into the same diagnostic.

## Goals / Non-Goals

Keep the error identity and the image independent. Leave Java crash decorations, permissions, the public Result shape and the CLI streams alone. No new Java class is required.

## Decisions

### D1. Preserve the direct layout result

Follow `svek`. When the diagnostic export succeeds, return its image data and the original typed dot error. Use a dot failure for empty output. Prioritize a writer failure or caller cancellation over a synthetic crash. Preserve the CLI status path without adding duplicate stderr. Keep raw dot output, including its syntactic diagnostics, and the suppressed SVG successful as upstream does.

Alternative: Mapping every image status to one generic failure loses the distinction between absence, timeout and failure.

### D2. Preserve a denied include without leaking paths

Carry a denial marker from access checks through TIM and the engine to the existing Go syntax diagnostic. Keep `errors.As` for the source line and `errors.Is` for the denial, using a wrapper with the existing diagnostic text. Rank denial before syntax in the WASM mapping. Preserve HTTP syntax handling for include diagnostics. Classify only a definitive denial after normal lookup.

Alternative: Matching diagnostic strings confuses an absent file with a denied one.

## Risks / Trade-offs

The current direct DOT test helper rejects any error. Adapt its failure assertions explicitly and keep strict success assertions. Exercise real handlers because an injected Graphviz error already reaches HTTP 503 today.
