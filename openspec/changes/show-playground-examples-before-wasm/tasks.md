# Tasks

## 1. Assemble previews

- [x] 1.1 Render the example catalog with the assembled module in both the local and release paths of `tools/site`. Extend the site tests to check successful generation, a failed example, checksum mismatch and the unpublished-release skip (design D1).
- [x] 1.2 Compare every generated SVG byte-for-byte with a fresh render of its exact catalog source by the assembled module. Include embedded source metadata and verify asset URLs work when the site is served under `/gopuml/` (design D1).

## 2. Browse examples and edit source

- [x] 2.1 Wire the initial display, menu and download link to the selected static SVG. Activate the renderer on textarea focus. Exercise the actual page bindings in CI: scrolling, focusing the menu, switching examples and downloading must cause zero renderer requests. Pointer and keyboard focus on the editor must share a single load per page (design D2).
- [x] 2.2 Handle pending, successful and failed live renders. Extend the playground tests with a delayed loader and a delayed render: change `hello` to `goodbye` during loading, check that the stale download disappears immediately, then verify the new download. Switch examples before an old render finishes and verify it cannot overwrite the selection. Cover syntax errors and browsing after a rejected load (design D3).
- [x] 2.3 Update the help in `site/index.html` and the playground description in `README.md` to distinguish browsing from editing. Check that the visible instructions describe loading on editor focus and the existing startup and error hints still apply (design D2, D3).

## 3. Verify the assembled site

- [x] 3.1 Serve `make site` and test a cold browser visit. View and download all menu entries, then focus and edit the source. Record bytes requested and time to the first example separately from time to the first edited SVG. Compare with the previous site under the same cache and network conditions (design D1, D2, D3).
- [ ] 3.2 Run `make lint test provenance wasm` and confirm the landing-page scenario mappings still pass. On approval, open the implementation PR, check its test and conformance jobs and run `openspec validate show-playground-examples-before-wasm --strict` (design D1, D2, D3).
