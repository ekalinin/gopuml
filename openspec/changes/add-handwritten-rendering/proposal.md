# Render handwritten diagrams

## Why

Closes issue #105. In `vega/nonreg/warnings/skinparam_handwritten`, gopuml
returns an empty SVG and an error. The recommended replacement, `!option
handwritten true`, silently draws the ordinary diagram.

## What Changes

- Honor both spellings in SVG and PNG. Keep the warning for the deprecated
  skin parameter and the ordinary drawing when neither setting is true.
- Draw data boxes using the handwritten flag already parsed for JSON, YAML
  and HCL. Retire the renderer rejection and its conformance exception.

Out of scope:

- New file formats, fonts, layout engines and changes to text export.

## Capabilities

### Modified Capabilities

- `styling` covers handwritten shapes and the warning shown for the old syntax.

## Impact

- **Code:** Reuse the preprocessing options and style extractor in
  `internal/uml` and `internal/jsondiagram`. Port the drawing wrapper in
  `internal/klimt` and install it in `internal/export`.
- **Conformance:** Add SVG and PNG references, regenerate the three parser
  dumps and compare the existing Vega case without an exception.
- **Documentation:** Update the README counts and exception kinds. Keep the
  landing page in sync with its published release.
- **Compatibility:** No new dependencies or public API changes.
