## MODIFIED Requirements

### Requirement: JavaScript rendering API

The JavaScript function SHALL accept source, format, diagram and page indexes, dark mode and metadata. It SHALL return native-identical SVG or PNG bytes, dimensions and error details. Preserve available image bytes alongside `graphviz-failed` or `graphviz-timeout` for DOT failures. Denied includes SHALL return `access-denied` with the line even when also syntax errors. A suppressed DOT SVG remains successful.

#### Scenario: Render in a browser

- **WHEN** a web page calls the render function with a sequence diagram and format `svg`
- **THEN** it receives an SVG document byte-identical to the native library's output for the same input
