# Tasks

## 1. Build the two resource readers

- [ ] 1.1 Add the playground build at the standard-library reader. Generate the allowed data-file inventory from the shipped libraries and retain their index and metadata. Check the inventory against the bundled files and exclusions. Build both variants, then run the standalone standard-library include with the network disabled after module load (design D1).
- [ ] 1.2 Connect the playground reader to same-origin browser assets and local files in Node. Compare its SVG bytes to the standalone module for `!include <tupadr3/font-awesome/server>`, `!include <C4/C4_Container>` and a bundled include nested in a host-supplied file. Check that missing host files, excluded libraries and user-supplied URLs cause no network request (design D1, D2).

## 2. Use the playground build on the page

- [ ] 2.1 Make local site assembly stage the playground module and its catalogued files. Serve it under `/gopuml/`. Extend the existing Chrome tests to verify zero renderer and library requests before focus, one WASM load on focus, and zero external library requests for a plain edit. Compare all 22 static previews and corresponding live SVGs with the standalone renderer (design D1, D4).
- [ ] 2.2 Test direct sprite inclusion both as the first edit and after an ordinary edit. Record requests for `tupadr3/puml.spm` and `tupadr3/sprite.spm` only, and verify an edit from `hi` to `goodbye` reuses both and downloads the exact edited SVG. Update the editor help to describe when library data loads (design D2).
- [ ] 2.3 Propagate resource errors to the initiating render and retry transient failures on the next edit. Independently return HTTP 503 for each of the two files. Verify source preservation, a load error, no partial image or download, recovery in the same tab and reuse of the successful retry (design D2, D3).
- [ ] 2.4 Hold a library request open. Type several edits, release it, and verify that only the latest pending source becomes downloadable without another keystroke. Repeat with an immediate Gantt menu selection and a late success or failure. Check its static image, status and download throughout (design D3).

## 3. Package and deploy one complete build

- [ ] 3.1 Add the playground archive to GoReleaser and document both artifacts in the README. Extend `TestReleaseConfig` to check the two build IDs separately. Produce a local snapshot and inspect both archives, their runtimes, license files, inventory and SHA-256 entries (design D4).
- [ ] 3.2 Extend `tools/site` and its release-server tests for both manifest formats. Exercise a valid playground archive, a standalone-only v0.5.0 manifest, a listed but missing archive, a checksum mismatch, an omitted catalogued asset and an unpublished release. Check the deployed layout and that each failure leaves deployment disabled (design D4).
- [ ] 3.3 Serve the assembled snapshot using the project URL prefix. Compare the first plain edit, first include in a warm editor, cached repeat and first edit containing an include. Record transferred response bytes and median time to a matching downloadable SVG for three visits per flow, with the same compiler, inputs, compression, empty cache, 40 Mbit/s download and 40 ms latency. Confirm that the plain first edit transfers fewer bytes and renders sooner than the standalone control (design D1, D2, D4).

## 4. Verify the implementation

- [ ] 4.1 Run `make lint test provenance wasm`, the assembled-site Chrome suite and the OpenSpec scenario coverage check. On approval, open the implementation PR, confirm the test and conformance jobs pass and run `openspec validate load-playground-stdlib-on-demand --strict` (design D1, D2, D3, D4).
