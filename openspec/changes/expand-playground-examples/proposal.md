# Expand the playground examples

## Why

The v0.5.0 landing page offers four examples, all sequence or activity diagrams.
A visitor who wants to try a class diagram, a Gantt chart or a data diagram
must supply their own source. The existing `landing-page/playground` case
passes even when an entire diagram family is missing from the menu.

## What Changes

- Offer a runnable example for each diagram type the released browser module
  can draw, including both activity syntaxes and each supported data format.
- Keep the four existing examples and the initial sequence diagram.
- Check the example catalog against the diagrams produced by the module.

Out of scope:

- New renderer features, output formats and changes to the WASM sandbox.

## Capabilities

### New Capabilities

### Modified Capabilities

- `landing-page`: specify which diagram types visitors can try from the example menu.

## Impact

- **Code:** Example sources in `site/playground.mjs` and their WASM integration test.
- **Conformance:** Extend the existing `landing-page/playground` case with the catalog scenario.
- **Compatibility:** Uses the SVG rendering API already shipped in v0.5.0.
