## MODIFIED Requirements

### Requirement: Error responses

Syntax errors SHALL return an image with HTTP 400 (200 on `POST /render`), `X-PlantUML-Diagram-Error` and `X-PlantUML-Diagram-Error-Line` using upstream line numbering. Undecodable URLs SHALL return the bad URL image with 200. Render failures including direct DOT crashes SHALL return 503 on all render routes, as upstream does, preserving any diagnostic image, its MIME type and dimensions.

#### Scenario: Syntax error by URL

- **WHEN** a client requests `GET /svg/<encoded>` for a diagram with a syntax error
- **THEN** the response has status 400 and contains the error image, and the error headers name the message and line

#### Scenario: Undecodable URL

- **WHEN** a client requests `GET /svg/@@not-valid@@`
- **THEN** the response status is 200 and the body is upstream's error image about a bad URL
