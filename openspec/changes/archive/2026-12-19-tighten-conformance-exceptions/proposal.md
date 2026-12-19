# Limit conformance exceptions to documented differences

## Why

A known geometry difference currently excuses every failure under the same case ID. The gogv trial also passed with two obsolete exceptions, including `state-diagram/history-style`.

## What Changes

- Identify exceptions by case, format and comparison kind. Fail on unrelated errors in a known case.
- Reject obsolete entries on complete runs and publish raw parity separately from accepted results.

Out of scope:

- Relaxing the 5% size tolerance, 0.90 SSIM, text comparisons or changing diagrams or their references.

## Capabilities

### Modified Capabilities

- `upstream-compatibility` tightens the CI decision and defines both report rates.

## Impact

- **Code:** `internal/conformance` and the report consumed by CI.
- **Conformance:** Migrate the current known differences in place after a full baseline. Preserve reasons and follow-up links.
- **Compatibility:** Only the harness and the report change. Partial runs cannot establish that a skipped comparison passes.
