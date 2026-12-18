# Propagate cancellation through rendering

## Why

The top-level `library-api/cancelled-context` test covers layout engines. URL includes and nested diagrams still start work with background contexts, and the HTTP timeout test uses a stand-in renderer.

## What Changes

- Make TIM, URL reads and embedded diagrams observe the current operation's deadline.
- Distinguish cancellation from syntax, an internal layout timeout and an unavailable resource.

Out of scope:

- New timeout flags, a JavaScript cancellation API or forced preemption of caller-provided synchronous file systems.

## Capabilities

### Modified Capabilities

- `library-api` defines cancellation for inspection, nested work and subsequent block renders.

## Impact

- **Code:** `internal/engine`, `internal/tim`, `internal/core`, `internal/klimt` and server integration tests.
- **Conformance:** Extend Go cancellation tests using controlled dependencies. Existing Java images remain the reference.
- **Compatibility:** Existing profile limits and the HTTP timeout status of 503 stay in force.
