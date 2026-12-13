## MODIFIED Requirements

### Requirement: Sandboxed resource access

Both WASM builds SHALL use the `SANDBOX` profile and resolve local includes only from files supplied by the host. The standalone module SHALL embed the native build's standard library and resolve its includes offline. The playground build SHALL resolve the same library from its release catalog, fetching only required data from its own site. Source text SHALL NOT select a network URL to fetch.

#### Scenario: Include supplied by the host

- **WHEN** the host passes a file named `style.iuml` in the render options and the source contains `!include style.iuml`
- **THEN** the include is resolved from the supplied file
- **AND** if that file includes a bundled library, the playground resolves that nested include as it would a direct include. Missing host files do not trigger a network lookup

#### Scenario: Standard library include

- **WHEN** the host supplies no files and the source is a sequence diagram that contains `!include <tupadr3/font-awesome/server>` and `Alice -> Bob : <$server> hi`
- **THEN** the render succeeds, and its SVG output is identical to the native build's output for the same source
- **AND** the standalone module also renders it after the network is disconnected
- **AND** on the playground, the first such render obtains only the needed library files. Changing `hi` to `goodbye` reuses them and produces the same SVG bytes as the standalone module for the edited source
