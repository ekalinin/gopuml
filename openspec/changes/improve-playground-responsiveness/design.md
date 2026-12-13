# Design

## Context

The on-demand loader serializes Go calls and tracks failed channels per call. `site/page.mjs` coalesces edits. `site/playground.mjs` discards obsolete results. `readAsset` currently waits through fetch and body decoding without an application deadline.

## Goals / Non-Goals

Bound browser channel waits and measure CPU responsiveness. Keep Go rendering serial, retain successful channel data, and avoid porting Java scheduling behavior. A worker is a separate decision.

## Decisions

### D1. Abort the underlying browser operation

Use a browser abort signal through fetch and body consumption. Start with a 30-second per-channel budget, clear the timer on all outcomes and test with controlled time. A timeout uses the existing failed-channel path, with successful channels retained. Suppress obsolete results using the existing revision check. Keep the file loader and runtime download unchanged.

Alternative: A promise race alone leaves the underlying read alive and may misattribute its result to another edit.

### D2. Separate network stalls from main-thread work

Hold a response open both before headers and during body transfer. Exercise retry, plain replacement and static Gantt selection. With a warm renderer, record input event delay and long tasks for a large class graph and a small sequence control. Document whether a worker merits its own change, including the cost of transferring bytes.

Alternative: Moving to a worker immediately would still leave an unbounded serialized network wait.

## Risks / Trade-offs

Thirty seconds is a proposed initial bound, not a measured user limit. Slow downloads may need a retry. Check behavior on a throttled connection. Archive the earlier library change first and preserve its delayed-result and retry requirements when merging this delta.
