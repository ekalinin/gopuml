# Design

## Context

BlockUmlBuilder maps to `engine.Parse`. SURL already has `security.Access.ReadURL(ctx, ...)`, yet `tim.fileAccess.openURL` supplies a background context. EmbeddedDiagram maps to the Creole atom and `engine.renderEmbedded`, which use a callback retained after inspection.

## Goals / Non-Goals

Stop work owned by the active call. No Java threading model or new goroutine per block is needed. Keep caller deadlines separate from dot and profile limits.

## Decisions

### D1. Carry cancellation through preprocessing

Pass the operation context down the TIM path, keeping the upstream render settings separate. Check at loop back edges, block boundaries and before and after remote work. Prefer the parent error when cancelled before converting a failure into a preprocessor diagnostic. Keep the profile timeout as a tighter bound where applicable.

Alternative: Polling only between blocks leaves a single long block and any outstanding network read running.

### D2. Bind nested work to the current operation

Propagate the active context during measurement and drawing through the embedded callback to nested parse and render. Keep it per invocation, including when the block came from a prior inspection. Propagate cancellation past the ordinary placeholder path. Preserve HTTP's buffered completion channel, timeout response and handling of client disconnects.

Alternative: Storing the inspection context on a reusable block can cancel unrelated future renders.

## Risks / Trade-offs

An HTTP response alone cannot demonstrate termination. Synchronize tests on a started read or layout and observe completion at the dependency. Use bounded waits only as failure guards.
