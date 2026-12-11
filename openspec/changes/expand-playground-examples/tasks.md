## 1. Example catalog

- [x] 1.1 Extend the playground examples to cover the browser-supported types in the landing page table and both activity syntaxes. Select each entry in a browser and check the editor, preview and SVG download (design D1).
- [x] 1.2 Map the new scenario to the existing playground case. Run `TestScenarioCoverage` and extend `TestPlayground` to check the named examples against the diagrams rendered by WASM (design D2).

## 2. Integration

- [x] 2.1 Compare coverage with the supported-types table in README.md and site/index.html and run `make lint test provenance wasm` (design D2).
- [ ] 2.2 Open the approved pull request, check its test and conformance jobs, and run `openspec validate expand-playground-examples --strict` (design D2).
