# Design

## Context

`make wasm site SITE_OUT=dist/gopuml` builds both variants. The Playwright server currently serves files without controlled compression. The on-demand library design timed editor focus or edits until a matching SVG became downloadable. The browser tests already compare bytes and observe requests.

## Goals / Non-Goals

Make the earlier experiment repeatable with a common toolchain and browser. No PlantUML Java benchmark, hosted analytics or artificial numerical latency threshold.

## Decisions

### D1. Count the bytes the workload uses

Inventory each actual module, runtime, loader and manifest once. Report raw and consistently gzipped file sizes separately from measured traffic. Serve both variants with the same compression policy, retaining original compressed library channels. Count encoded response bodies including the loader and catalog. Keep page and example traffic separate. Require the plain transfer advantage and no unnecessary channel requests.

Alternative: Comparing .wasm sizes alone misses moved code, a larger catalog and unexpected eager downloads.

### D2. Compare complete edits

Use fresh Chrome contexts and the same site over loopback, substituting only the verified renderer files. In at least three cold trials per variant, time focus through the matching downloadable SVG, then time the first sprite edit and a cached edit in the same tab. Record environment, cache settings and network assumptions. Publish samples and medians in the job summary and artifact, including available evidence on failure.

Alternative: Measuring module compilation alone omits initialization, input debounce and rendering.

## Risks / Trade-offs

Runner noise affects elapsed time. Treat missing measurements, incorrect output and deterministic transfer regressions as failures. Keep elapsed time informational and identify unavailable samples explicitly.
