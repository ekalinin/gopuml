## 1. Verify snapshot contents

- [ ] 1.1 Add the read-only snapshot job and extend the workflow checks. Verify packaging inputs trigger it and no publication token or deployment step is present (design D1).
- [ ] 1.2 Run `goreleaser release --snapshot --clean` in a disposable CI workspace. Confirm the six CLI archives and both WASM archives have matching SHA-256 entries, expected names and complete inventories. Check the native runner's CLI version (design D1).

## 2. Run the packaged playground

- [ ] 2.1 Feed the snapshot through the Pages reader and run Chrome at `/gopuml/`. Require an offline standalone render, a static preview, a plain edit and the same sprite SVG after `!include <tupadr3/font-awesome/server>` (design D2).
- [ ] 2.2 Verify failure on an absent manifest, bad hash, absent advertised archive and a rehashed archive missing one catalogued file. Verify an older standalone-only manifest still works. Document local reproduction and confirm the existing tag-only release test passes (design D2).

## 3. Integration

- [ ] 3.1 Run `make test wasm`. Check that all existing scenarios still have cases (design D2).
- [ ] 3.2 Check `README.md` counts against `conformance-report.md` and the format table against `site/index.html`, then run `make lint` and `make provenance` (design D2).
- [ ] 3.3 With user approval, push the isolated branch, open a PR and verify the `test` and `conformance` jobs pass (design D2).
- [ ] 3.4 Run `openspec validate verify-release-archives-in-ci --strict` and resolve any diagnostics (design D2).
