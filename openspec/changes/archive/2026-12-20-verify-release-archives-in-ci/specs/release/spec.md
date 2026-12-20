## MODIFIED Requirements

### Requirement: Release gate

Only pushed `v*` release tags SHALL run the release workflow. Lint and tests SHALL succeed before publishing. PRs that change packaging or assembly inputs SHALL verify a nonpublishing snapshot, including archive checksums and contents, site assembly and a browser render from the packaged assets. The verification SHALL fail on any mismatch and SHALL have no publication or deployment permissions.

#### Scenario: Failing tests

- **WHEN** a `v*` tag is pushed on a commit whose tests fail
- **THEN** the workflow fails before publishing, and no release is created
- **AND** in PR verification an invalid snapshot fails the check without publishing anything
