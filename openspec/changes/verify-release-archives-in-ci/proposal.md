# Verify release archives before tagging

## Why

`release/release-artifacts` checks configuration and Chrome tests run a locally staged site. A packaging change can move library files in the real archive without affecting either test.

## What Changes

- Run a nonpublishing snapshot on pull requests affecting packaging and its inputs.
- Verify the manifest, all eight archives and their contents. Assemble the site from verified snapshot data and exercise it at `/gopuml/`.

Out of scope:

- Publishing, creating tags, deploying test sites or changing how older releases select the standalone archive.

## Capabilities

### Modified Capabilities

- `release` adds a pre-tag packaging check alongside the tag-only publication gate.

## Impact

- **Code:** CI workflow, release tests, `tools/site` and browser checks.
- **Conformance:** Exercise the same archive reader used by Pages. No diagram or reference changes.
- **Compatibility:** No new credentials or deployed endpoints. The existing tag workflow remains responsible for publishing.
