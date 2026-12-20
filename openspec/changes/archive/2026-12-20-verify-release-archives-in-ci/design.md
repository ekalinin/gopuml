# Design

## Context

`.goreleaser.yaml` stages the Go runtime and the playground inventory. `tools/site.downloadModule` selects an archive by the exact tag-derived filename and checks SHA-256. `make site` bypasses this reader. The release workflow requires a tag and write access.

## Goals / Non-Goals

Exercise the release path with unprivileged local inputs. No new upstream PlantUML code, deployment trigger or change to version selection for real releases.

## Decisions

### D1. Build and inspect an isolated snapshot

Use a separate read-only CI job with full checkout history, the release toolchain and GoReleaser v2 in snapshot mode. Include configuration, hooks, Go inputs, stdlib, site assembler, browser tests, workflows and notices in trigger coverage. Validate each platform and architecture pair, CLI binaries and README, runtime, loaders, catalog paths, notices and checksums. Keep the generated dist directory separate from normal site builds.

Alternative: Testing parsed YAML alone cannot verify archive paths or a loader copied by a build hook.

### D2. Exercise the production reader with the snapshot version

Use the actual version in the snapshot manifest and a loopback fixture. Call the existing archive selection, unpacking and assembly routines in a tools/site integration test with that tag. Keep the checked-in page release marker intact. Use the verified standalone module for comparison and the verified playground for the assembled site. Independently exercise the old manifest fallback.

Alternative: Renaming archives to the current page tag can hide broken release naming.

## Risks / Trade-offs

A missing manifest normally skips deployment. Require a manifest, an assembled site and a successful include in this job. For a missing-channel test recompute its fixture checksum so the content check itself is exercised.
