# Design

## Context

The on-demand loader serializes Go calls and tracks failed channels per call. `site/page.mjs` coalesces edits. `site/playground.mjs` discards obsolete results. Before this change, `readAsset` waited through fetch and body decoding without an application deadline.

## Goals / Non-Goals

Bound browser channel waits and measure CPU responsiveness. Keep Go rendering serial, retain successful channel data, and avoid porting Java scheduling behavior. A worker is a separate decision.

## Decisions

### D1. Abort the underlying browser operation

Use a browser abort signal through fetch and body consumption. Allow 30 seconds per channel and clear the timer on all outcomes. A timeout uses the existing failed-channel path, with successful channels retained. Keep the file loader and runtime download unchanged.

After the existing 300 ms input debounce, give an older download one more 300 ms interval to finish and populate the cache. If the newer edit is still waiting, abort only the older render's library reads. Run the latest source as soon as the older render settles. The existing revision check suppresses stale failures. Selecting a static example clears queued work immediately.

Alternative: A promise race alone leaves the underlying read alive and may misattribute its result to another edit.

### D2. Separate network stalls from main-thread work

Hold a response open both before headers and during body transfer. Exercise retry, plain replacement and static Gantt selection. With a warm renderer, record input event delay and long tasks for a large class graph and a small sequence control. Document whether a worker merits its own change, including the cost of transferring bytes.

Alternative: Moving to a worker immediately would still leave an unbounded serialized network wait.

## Risks / Trade-offs

Thirty seconds is an initial bound. A slow download may need a retry. Editing during a transfer can restart an incomplete file even if both diagrams need it. A completed file stays cached. The deadline covers each browser library file separately and does not interrupt CPU work.

## Local verification

With the same WASM bytes and a server holding `tupadr3/sprite.spm` open, replacing the include with a plain message on main still showed no download after 4 seconds. With the change, a matching SVG was available after 701 ms while the response was still held. At 4 Mbit/s and 150 ms simulated latency, the first sprite edit loaded both files. A second edit reused them. Both downloads matched the standalone renderer.

On an Apple M3 Pro with Go 1.26.0 and Chrome 159.0.8154.113, warm both diagrams once and alternate five runs of each. For the sequence use `Alice -> Bob : hello`. For the class tree declare `class C0`, then add `C{floor(i/2)} --> C{i+1}` for i from 0 to 253. Check each SVG's `data-diagram-type`. At entry to `plantuml.render`, dispatch ArrowLeft through the Chrome DevTools Protocol and measure the delay from the event timestamp to its keydown handler. Count overlapping `longtask` entries with a PerformanceObserver. The render interval excludes the editor debounce.

| Diagram | Median render | Median key delay | Long tasks in five runs | SVG bytes |
|---|---:|---:|---:|---:|
| Sequence | 3.3 ms | 3.9 ms | 0 | 2,981 |
| Class tree with 255 nodes | 208.4 ms | 209.9 ms | 5 (197-216 ms) | 440,973 |

Prototype a Web Worker separately for large graphs. Transfer the SVG buffer and measure input delay and time to a downloadable result, including worker startup and message delivery. The class tree blocked input in every run. Keep these machine-specific timings informational.
