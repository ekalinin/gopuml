# Playground example catalog

## Context

`site/page.mjs` populates the menu from the ordered examples in
`site/playground.mjs`. Its first item supplies the initial source. The
released WASM module already draws every family listed in the delta spec.

## Goals / Non-Goals

Visitors can select, edit and download a small working diagram for each type.
The change uses the existing browser renderer and requires no upstream port.

## Decisions

### D1. Keep examples with the playground

Append standalone name/source pairs to the existing array. Give related types
such as class and object their own choices, since they use different source
syntax. Omit DOT while the sandbox suppresses its drawing.

Alternative: loading examples from conformance fixtures would require shipping
those files with the page and picking examples suitable for visitors among
fixtures intended to exercise renderer edge cases.

### D2. Verify catalog coverage through the WASM API

Extend `TestPlayground` to check the expected choices and the SVG from every
example. Link the new scenario to that test through the existing playground
case. Exercise selection, preview and the download link in a browser.

Alternative: a minimum menu size would pass if one diagram family were
replaced with another example from an already covered family.

## Risks / Trade-offs

Several related families report the same SVG diagram type. Separate named
choices and a browser check keep those examples visible as distinct use cases.
