## 1. Conformance cases first

- [x] 1.1 Add three styling cases for `!option handwritten true`, the deprecated skin parameter and a JSON box. Run `make reference`, regenerate the sequence, class and activity parser dumps and verify scenario coverage (design D1).

## 2. Render handwritten shapes

- [x] 2.1 Port the drawing wrapper and six shape conversions. Check fixed-seed coordinates and drawing after an applied change against Java (design D2).
- [x] 2.2 Connect both switches, data boxes and the exporter. Check SVG and PNG for `A -> B`, the deprecated warning and the disabled option. Pass the preprocessing artifact into the sequence reference tests and remove the resolved rejection and exceptions (design D1, D2).

## 3. Integration

- [x] 3.1 Run `make test wasm` and `make conformance REQUIRE=all` on arm64. Require zero failures, no stale exceptions and no other regressions (design D1).
- [x] 3.2 Update README.md from the report and check site/index.html against its published release. Run `make lint` and `make provenance` (design D1).
- [ ] 3.3 With user approval, push the branch, open a PR and verify test and conformance on Linux/amd64 with `GO_IN_IMAGE=1` (design D1).
- [x] 3.4 Run `openspec validate add-handwritten-rendering --strict` (design D1).
