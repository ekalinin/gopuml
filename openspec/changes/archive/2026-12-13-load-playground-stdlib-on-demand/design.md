# Deliver standard-library files with the playground

## Context

`internal/stdlib` already ports the upstream `Stdlib` and `SpmChannel` readers. Both native Go and the public WASM build embed `home.spm` and the upstream library files. Lookups resolve aliases, read metadata and decode the requested library channel (PlantUML source, sprites, images, SVG or JSON). Channel decoding currently uses `sync.Once`, which also retains errors. Some upstream-compatible callers treat a missing channel as missing content. That behavior can turn a network failure into an apparently successful, incomplete diagram.

A local prototype used Go 1.26.0 and compared SVGs with the published v0.5.0 module. The table shows medians of three cold Chrome visits per flow on a local static server at 40 Mbit/s and 40 ms latency, with the browser cache disabled. Traffic includes compressed renderer and loader responses and the transferred channel files for that step.

| Editor action | Standalone | Playground prototype | Bytes transferred, standalone / playground |
| --- | ---: | ---: | ---: |
| First edit, plain sequence | 4.366 s | 2.630 s | 20,485,414 / 11,783,548 |
| First library include after the plain edit | 0.445 s | 0.754 s | 0 / 1,235,557 |
| Edit using that library again | 0.328 s | 0.328 s | 0 / 0 |
| First edit, pasting the include immediately | 4.472 s | 3.048 s | 20,485,414 / 13,019,105 |

The include was `!include <tupadr3/font-awesome/server>`. Its first use needed `puml.spm` (236,337 bytes) and `sprite.spm` (999,220 bytes). All 22 catalog examples, this sprite, C4 and a nested include produced byte-identical SVGs. These measurements describe the prototype. Production timings depend on the connection.

## Goals / Non-Goals

Reduce bytes and time from editor focus to the first edited diagram. Keep the standalone WASM usable offline and preserve its JavaScript API, output and sandbox. The change is confined to delivering existing PlantUML v1.2026.9 resources. New syntax, diagram support and transport compression are outside its scope.

## Decisions

### D1. Build two WASM variants from the same renderer

Keep the existing standalone target as the default. Use a playground-only Go build tag at the standard-library file reader. Keep the small list of libraries and their metadata embedded. Externalize the data channels the renderer already reads. Reuse the existing decoder, license exclusions and alias resolution. Determine assets from the pinned, redistributable library files at build time. The prototype found 50 external files. Their count belongs to the release inventory.

Alternative: scanning editor text for `!include` misses a library referenced by a host-supplied file, a macro or a library alias. The reader sees the resolved request in each case.

### D2. Load only catalogued assets and preserve errors across the render boundary

Generate the loader's lookup table and the asset inventory from the same files. Resolve known entries relative to the module, including when hosted under `/gopuml/`. In the browser fetch from the same origin, without following off-site redirects. In Node read the assembled files locally so preview generation needs no network. Diagram text and host file names are never fetch URLs. Bind asset URLs to their build so a cached loader cannot silently mix library data from a later deployment.

Reuse successful channel reads within the page. Distinguish a transient read failure from an absent library member. Keep the existing lookup semantics for the latter and let the next edit retry the former. Propagate the asset error to the current render even when an upstream-compatible caller swallows the read error. A failed sprite must never produce a downloadable diagram with the sprite missing.

Alternative: caching a rejected load for the life of the page made the prototype repeat a line-2 include error after the connection recovered. Retrying the read alone still allowed a partial SVG to be marked as successful.

### D3. Keep the preview, status and download tied to the current source

Reuse the existing playground generation counter, input debounce and immediate static selection. Associate errors with the render that requested the asset. The prototype serviced one render at a time to keep this association. A newer live edit can therefore wait behind the active library request. Coalesce pending editor text to the latest edit. Keep typing and menu selection available throughout. On completion, a superseded render may update only the resource cache. A new keystroke or page reload must not be needed to render the latest pending source.

Alternative: starting a separate module for each edit duplicates the renderer and its cache. A page-wide error flag can attribute an old failure to a newer edit.

### D4. Select the release archive before assembling the site

Publish `gopuml_<version>_playground.tar.gz` alongside `gopuml_<version>_wasm.tar.gz`, from the same tag and Go toolchain. Include the matching loader, Go runtime, module, resource inventory and library data with their relative paths, plus the license and notices. Generate both SHA-256 entries with GoReleaser. Verify a local snapshot through the same archive reader used by Pages.

Use the presence of the playground archive's exact entry in the named release's `checksums.txt` to select it. A missing checksums file retains the existing unpublished-release skip. An older manifest listing only the standalone archive selects that archive. A listed playground archive that fails verification or is incomplete fails the build. The current unpacker accepts three basenames and drops directory paths. For the playground archive, validate archive-relative paths and require every catalogued file before reporting deployment success. Do not source missing files from the checkout. Preserve license and notice delivery beside the module as required by the landing-page spec.

`make site` assembles a local playground build and uses its own Node loader to generate previews. `make wasm` continues to build the standalone bundle. Both the local and release paths serve the same layout under the Pages project path.

Alternative: adding the playground binary and its assets to the existing standalone archive would make every standalone download carry both variants.

## Risks / Trade-offs

- The first use of a library in an already loaded editor adds network latency. Measure that path separately from the cold first edit and the cached repeat. Use byte counts, asset requests and SVG equality for deterministic CI checks. Record browser timings under controlled conditions.
- Asset failures can arrive after another edit or selection. Hold a request open in a browser test, replace the source or choose a static example, then release it with success and with HTTP 503. Check the displayed image, status and downloadable bytes.
- PNG rendering and other callable formats still belong to the public renderer contract. The user-facing playground serves SVG. The public build retains its existing format and offline coverage.

## Migration

Ship the reader, build and Pages selection together. While the site names v0.5.0, it can still assemble from that release's standalone archive. The optimization becomes public when the site names a release that contains the new archive and Pages deploys successfully. A rollback can redeploy the previous site with its original verified release assets.

## Implementation measurements

The local GoReleaser snapshot used Go 1.26.0 for both builds. The Pages
assembler verified each archive and generated its previews. Chrome opened
each site under `/gopuml/` in a fresh context with caching disabled, a
40 Mbit/s download and 40 ms latency. The server sent gzip for
the module and scripts and the original compressed bytes for library channels.
Times are medians of three visits per flow, from focusing or editing the source
until the matching SVG was available to download. Bytes are encoded renderer
and library response bodies for that step.

| Editor action | Standalone | Playground | Bytes transferred, standalone / playground |
| --- | ---: | ---: | ---: |
| First edit, plain sequence | 4.364 s | 2.719 s | 20,486,157 / 11,784,510 |
| First sprite include after the plain edit | 0.441 s | 0.753 s | 0 / 1,235,557 |
| Edit using the same sprite again | 0.327 s | 0.330 s | 0 / 0 |
| First edit, pasting the sprite include | 4.471 s | 3.152 s | 20,486,157 / 13,020,067 |

The first sprite include fetched only `tupadr3/puml.spm` (236,337 bytes) and
`tupadr3/sprite.spm` (999,220 bytes). The cached edit fetched neither.
All 22 static previews and live results matched the standalone SVGs byte for
byte. The packaged inventory matched all 50 shipped data channels.
