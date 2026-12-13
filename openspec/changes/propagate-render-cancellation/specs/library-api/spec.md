## MODIFIED Requirements

### Requirement: Concurrency and cancellation

Independent concurrent renders SHALL be safe and isolated. Inspection and rendering SHALL honor their own context cancellation and deadlines through preprocessing, URL includes, embedded diagrams and running layouts, including built-in layouts and named dot processes. Cancellation SHALL stop dependent work and return the context error. A later block render SHALL use its own context.

#### Scenario: Concurrent renders

- **WHEN** two goroutines render different diagrams with different themes at the same time
- **THEN** each output is identical to rendering that diagram alone

#### Scenario: Cancelled context

- **WHEN** the context of a class diagram render is cancelled while the layout runs, with or without a named `dot`
- **THEN** the layout is stopped, a named `dot` process with it, and the render returns the context error
- **AND** if cancellation occurs instead during a pending URL include or nested layout, that operation stops and the caller receives the context error without a substitute syntax or graph failure
- **AND** ending an already completed inspection's context does not prevent a later render with a fresh context
