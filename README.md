# gopuml

A Go reimplementation of [PlantUML](https://plantuml.com) v1.2026.9 (MIT
variant). It reads the same diagram language and produces the same SVG, PNG
and text output, and it works as:

- a command line that replaces `java -jar plantuml.jar`
- a Go library
- an HTTP server compatible with PlantUML's built-in server and the main
  plantuml-server routes
- a WebAssembly module for browsers and Node.js

No JVM and no Graphviz are needed: class, description (use case, component,
deployment), state, legacy activity, Chen EER, JSON, YAML and HCL diagrams are
laid out by [gogv](https://github.com/ekalinin/gogv), a Go implementation of
Graphviz `dot`.

A run of `make bench` on an Apple M3 Pro gives these times for the upstream
jar (`java -jar plantuml.jar`, with Graphviz `dot`), gopuml with the same
`dot`, and gopuml with gogv, its default. The
[comparison on the landing page](https://ekalinin.github.io/gopuml/#comparison)
has every diagram type and how the times are measured.

| | PlantUML | gopuml (dot) | gopuml (gogv) |
|---|---:|---:|---:|
| Start time (one small sequence diagram) | 804 ms | 14 ms | 14 ms |
| Rendering: packet (17 cases) | 976 ms (57 ms per case) | 28 ms (1.6 ms per case) | 22 ms (1.3 ms per case) |
| Rendering: mindmap (30 cases) | 899 ms (30 ms per case) | 23 ms (0.8 ms per case) | 20 ms (0.7 ms per case) |
| Rendering: salt (39 cases) | 941 ms (24 ms per case) | 45 ms (1.2 ms per case) | 36 ms (0.9 ms per case) |
| Rendering: chen_eer (31 cases) | 992 ms (32 ms per case) | 176 ms (5.7 ms per case) | 38 ms (1.2 ms per case) |

The [landing page](https://ekalinin.github.io/gopuml/) has a
[playground](https://ekalinin.github.io/gopuml/#playground) where you can
browse examples and download their SVGs. Focusing the source editor loads
WebAssembly to render your edits in the browser. The examples cover every
supported diagram type apart from dot diagrams.

## Supported diagrams and formats

| Diagram type | SVG | PNG | TXT / UTXT |
|---|---|---|---|
| Sequence | yes | yes | yes |
| Class and object | yes | yes | TXT only |
| Use case, component, deployment and archimate | yes | yes | no |
| State | yes | yes | no |
| Activity (new syntax) | yes | yes | TXT only |
| Activity (legacy syntax) | yes | yes | no |
| Packet | yes | yes | no |
| Gantt | yes | yes | yes |
| Mindmap | yes | yes | no |
| WBS | yes | yes | yes |
| Timing | yes | yes | no |
| Salt | yes | yes | no |
| Chen EER | yes | yes | no |
| Dot | yes, with `PLANTUML_SECURITY_PROFILE=INTERNET_WITH_DOTSVG` or `INSECURE` | yes | no |
| JSON | yes | yes | no |
| YAML | yes | yes | no |
| HCL | yes | yes | no |

The preprocessor (`!include`, `!define`, functions, all 74 builtins, JSON),
themes, skin parameters, styles and creole are supported, including diagrams
embedded in text with `{{` ... `}}`, and so is the PREPROC output
(`--preproc`). Use `!option handwritten true` for hand-drawn outlines in SVG
and PNG.

The standard library of upstream v1.2026.9 is bundled (`!include
<C4/C4_Container>`, `!include <awslib/AWSCommon>` and the other libraries that
`plantuml -stdlib` lists), apart from nine libraries whose license could not
be verified or does not allow bundling them (see `NOTICE`). Sprites are drawn:
monochrome, color, image and SVG sprites defined in a diagram, and the sprites
and images of the standard library.

Other diagram types (nwdiag, EBNF, and so on) are
reported with an explicit
"... diagrams are not supported yet" error image instead of a wrong drawing.

Compatibility is measured against upstream PlantUML v1.2026.9 with a
conformance suite of 1057 cases (upstream's Vega test corpus plus curated
cases). Of these, 1029 pass, with 24 documented known differences
(`testdata/conformance/known-differences.yaml`) and 4 cases of diagram types
that are not supported yet. Most SVG outputs are byte-identical to upstream's,
except the encoded source in `<?plantuml-src ...?>`, which uses a different
deflate implementation and decodes to the same text.

## Installation

The [release](https://github.com/ekalinin/gopuml/releases) includes CLI
archives for Linux, macOS and Windows on amd64 and arm64
(`gopuml_<version>_<os>_<arch>.tar.gz`, `.zip` on Windows), a standalone
WebAssembly archive and a separate playground archive. Each archive includes
`LICENSE` and `NOTICE`. The CLI archives also contain this README.
`checksums.txt` lists the SHA-256 of every archive.
Download the archive of your system and `checksums.txt` from the release page,
or with the GitHub CLI:

```sh
gh release download v0.7.0 --repo ekalinin/gopuml -p '*_darwin_arm64.tar.gz' -p checksums.txt
```

or with `curl`:

```sh
curl -fLO https://github.com/ekalinin/gopuml/releases/download/v0.7.0/gopuml_0.7.0_darwin_arm64.tar.gz
curl -fLO https://github.com/ekalinin/gopuml/releases/download/v0.7.0/checksums.txt
```

then check and unpack it:

```sh
shasum -a 256 --ignore-missing -c checksums.txt   # sha256sum on linux
tar xzf gopuml_0.7.0_darwin_arm64.tar.gz plantuml
./plantuml --version
```

The macOS binaries are not signed. When a browser downloaded the archive,
macOS blocks the binary until its quarantine attribute is removed:

```sh
xattr -d com.apple.quarantine plantuml
```

With Go 1.26 or later, the command line can also be installed from source:

```sh
go install github.com/ekalinin/gopuml/cmd/plantuml@v0.7.0
```

## Building

Go 1.26 or later is needed. In a checkout of this repository:

```sh
go build -o plantuml ./cmd/plantuml
./plantuml --version
```

## Command line

The command line accepts the flags of `java -jar plantuml.jar`. Flags that
this implementation does not provide (for example `--pdf`) are rejected with
exit status 1 instead of being silently ignored.

```sh
printf '@startuml\nAlice -> Bob : hello\n@enduml\n' > diagram.puml

./plantuml diagram.puml              # writes diagram.png (PNG is the default)
./plantuml --svg diagram.puml        # writes diagram.svg
./plantuml --txt diagram.puml        # writes diagram.atxt
./plantuml --svg -o out diagram.puml # writes out/diagram.svg
./plantuml --check-syntax diagram.puml

printf 'Alice -> Bob\n' | ./plantuml -p --svg > pipe.svg
printf 'Alice -> Bob\n' | ./plantuml -syntax

./plantuml --encode-url diagram.puml
./plantuml --extract-source diagram.svg
./plantuml --help
```

Exit statuses are upstream's: 0 on success, 50 when no input file is found,
100 when no diagram is found, 200 when a diagram has an error.

## Library

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/ekalinin/gopuml"
)

func main() {
	src := "@startuml\nAlice -> Bob : hello\n@enduml\n"
	res, err := gopuml.Render(context.Background(), src, &gopuml.Options{Format: gopuml.SVG})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("%dx%d %s\n", res.Width, res.Height, res.Description)
	os.WriteFile("diagram.svg", res.Data, 0o644)
}
```

`Render` can return a diagnostic image together with a syntax or Graphviz
error. Check the result even when the error is non-nil. Use `errors.As` with
`*gopuml.SyntaxError` for the line and message. A denied include also matches
`errors.Is(err, gopuml.ErrAccessDenied)`. A missing file in an allowed
directory only reports a syntax error.

`gopuml.Render` counts every block in `Result.Diagrams` and preprocesses
the source through the selected block. Earlier definitions remain available
to `!includedef`. Includes in later blocks are never read. Use
`gopuml.Inspect` to preprocess and check all blocks, then `Block.Render`
to draw a page. Both APIs can resolve includes from an `fs.FS` given in
the options.

`gopuml.Encode` and `gopuml.Decode` convert sources to and from the text
of server URLs.

## HTTP server

```sh
./plantuml --http-server:8080
```

The CLI listens on port 8080 by default. It serves `GET /svg/<encoded>`,
`/png/<encoded>`, `/txt/<encoded>`, `/utxt/<encoded>`, dark mode routes,
`POST /svg`, `/png` and `/txt` with raw source, `POST /render` with a JSON body,
`/coder`, `/check`, `/language` and `/serverinfo`. All routes also work under
`/plantuml/`.

To embed the same handler in a Go application, mount it on your own mux.
This example serves the full API under `/plantuml/` and also accepts raw
source at `POST /svg`. The application chooses the address and owns shutdown.

```go
package main

import (
	"log"
	"net/http"

	"github.com/ekalinin/gopuml/server"
)

func routes() http.Handler {
	h, err := server.New(server.Config{})
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/plantuml/", h)
	mux.Handle("POST /svg", h)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("127.0.0.1:9090", routes()))
}
```

The zero value of `server.Config` uses the same defaults as the CLI.
`SecurityProfile` defaults to `PLANTUML_SECURITY_PROFILE` or `INTERNET` if
the variable is unset or unrecognized. An unknown explicit profile returns
an error. `MaxBodySize` limits request bodies and decoded sources to 1 MiB
by default. `Timeout` defaults to 60 seconds per request.

## WebAssembly

```sh
make wasm
```

This writes `plantuml.wasm`, Go's `wasm_exec.js` and the ES module loader
`plantuml.mjs` into `dist/wasm`:

```js
import { load } from './plantuml.mjs';

const plantuml = await load();
const result = await plantuml.render('@startuml\nAlice -> Bob\n@enduml', { format: 'svg' });
// result.data is a Uint8Array; result.error is null or { kind, message, line }.
```

The standalone `gopuml_<version>_wasm.tar.gz` archive includes the standard
library and works offline after the module loads. The separate
`gopuml_<version>_playground.tar.gz` archive ships the same renderer with
external standard-library files. Its loader reads each file on first use
from the same site in a browser or from local files in Node.js. Keep the
archive layout intact. `make site` uses this build for the editor and its previews.
Releases through v0.5.0 provide the standalone archive only.

In the browser, the playground allows 30 seconds
per library file, including the response body. A failed download leaves
the source editable and hides the incomplete result. Edit again to retry
the missing file. Successfully loaded files stay available in the tab.
If a newer edit is waiting, the editor cancels the old download after
600 ms without further input and renders the latest source.

The module runs in the `SANDBOX` security profile. User-supplied includes come from
the `files` option. A denied URL reports `access-denied` and a missing host
file reports `syntax`. Both errors include the source line. A failed DOT
layout can return a diagnostic image alongside `graphviz-failed` or
`graphviz-timeout`.

Class, description, state, legacy activity, Chen EER, JSON,
YAML and HCL diagrams are laid out by gogv, as in the native build.

## Graphviz

Class, object, description, state, legacy activity and Chen EER diagrams are
laid out by gogv, a Go implementation of Graphviz `dot` that is built into the
command line, the library and the WebAssembly module, so no Graphviz is
needed. A Graphviz `dot` named by `--dot-path` (or the library option) or by
the `GRAPHVIZ_DOT` environment variable lays them out instead; a `dot` on
`PATH` is not used. Name one to get upstream's exact layout, or orthogonal
lines with `skinparam linetype ortho`, which gogv does not support yet and
draws as splines. `./plantuml --check-graphviz` reports the engine in use.
The references were made with Graphviz 14.0.1; the cases that gogv lays out
differently are listed as known differences. Sequence diagrams, activity
diagrams in the new syntax, packet diagrams, gantt diagrams, mindmap diagrams,
WBS diagrams, timing diagrams and salt diagrams do not need a graph layout.

For class diagrams without groups, `!pragma layout smetana` uses Smetana's
box sizes, spacing defaults, association role placement and canvas margins.
The selected engine still positions nodes and routes edges.

JSON, YAML and HCL diagrams are always laid out by gogv, also when a `dot` is
named, as upstream lays them out with its own port of Graphviz and never with
Graphviz itself.

Dot diagrams (`@startdot`) are drawn by the layout engine itself, as upstream
does: gogv, or the `dot` named by `--dot-path` or `GRAPHVIZ_DOT`. Their SVG
needs the `INTERNET_WITH_DOTSVG` or `INSECURE` security profile
(`PLANTUML_SECURITY_PROFILE`); in the other profiles, which include the
defaults of the command line, the library, the server and the WebAssembly
module, it is upstream's "This feature has been suppressed" notice.

gopuml uses gogv v0.5.0 to draw `@startdot` PNGs in every security
profile, including `SANDBOX` in WebAssembly. The built-in renderer draws at
96 dpi with embedded Liberation fonts covering Basic Latin, Latin-1
Supplement, Latin Extended-A, Greek and Cyrillic. Other characters occupy
space but appear blank. A named `dot` still supplies its own `-Tpng` output.

## Conformance suite

`make conformance` renders every case with this implementation and compares
the outputs with the references of upstream PlantUML, which `make reference`
records in a Docker image (`tools/reference/Dockerfile`). The comparison
writes `conformance-report.md`. For each diagram type and format, **parity**
is the share of supported cases that match the reference. **Acceptance**
also counts documented differences. Both rates exclude unsupported cases
and show `N/A` if there are no supported cases.

Each entry in `testdata/conformance/known-differences.yaml` requires a
unique case `id`, a `format`, a comparison `kind` and a `reason`. The optional
`resolvedBy` names the follow-up change. A size exception for an SVG
still fails on a missing label in that SVG or incorrect TXT output.

| Format | Allowed kinds |
| --- | --- |
| `svg` | `size`, `ssim`, `text`, `error` |
| `png` | `size`, `ssim` |
| `txt`, `utxt` | `text`, `unsupported-format` |
| `preproc` | `text` |

An `unsupported-format` entry requires the corresponding renderer error.
A missing file alone never qualifies. An `error` entry requires the
exact `error.line` and single message in `error.messages`. Missing references,
unexpected crashes and loss of support for a case with an exception
always fail.

CI requires all groups on every pull request and push to `main`. The full
Go run fails on any uncovered difference, a deleted case with an exception
or an excepted comparison that now passes. Skipped checks, filtered runs
and the Java self-check cannot retire an exception. CI attaches the report
and shows it in the run summary even on comparison failure.

On a linux/amd64 host, these commands reproduce the CI run:

```sh
make reference
make conformance REQUIRE=all GO_IN_IMAGE=1
```

`GO_IN_IMAGE=1` renders the outputs of this implementation in the reference
image. They are laid out by gogv, not by the Graphviz of the image, so on any
host, arm64 included, a native run gives the results of CI:

```sh
make reference
make conformance REQUIRE=all
```

## Release archive check

For pull requests that change packaging or its inputs, the read-only
`snapshot` job builds all six CLI archives and both WASM archives. It checks
their names, SHA-256 sums and contents, then runs the native CLI with
`--version`. The Pages reader assembles the site from the playground archive.
The browser tests exercise it at `/gopuml/` and compare renders with the
standalone WASM archive. The job does not publish or deploy anything.

To reproduce the check, use a fresh checkout with full Git history, the Go
version in `go.mod`, GoReleaser v2, Node.js with npm, Python 3 and Chrome.
**The first command deletes the existing `dist/` directory.**

```sh
goreleaser release --snapshot --clean
go test -count=1 -tags snapshot -run '^TestReleaseSnapshot$' -v . ./tools/site
(cd tools/site/testdata/browser && npm ci --ignore-scripts && npm test)
```

## Performance check

The `benchmark` job compares every pull request with the commit it merges
into. `tools/benchcmp` builds both commits and alternates their runs over
six rounds on the same runner, using the curated cases of the pull request.
The first comparison against an SVG-only base took about six minutes on
darwin/arm64. CI allows 20 minutes for the job.

Each row measures one complete pass over a type and format. For example,
`sequence` renders all curated sequence cases as SVG. `sequence/png` renders
only the sequence cases that list `png` in `formats`. A type without PNG
cases has only its SVG row.

The run summary shows medians and sample counts for the base and the pull
request. The `benchmark-report` artifact contains the table and raw samples.
A new row with no base result shows its measurements without a percentage
change. Each matched row fails independently if median `B/op` or `allocs/op`
increases by **more than 5%**. Changes in `ns/op` are informational because
timing varies on shared runners. A pull request that needs more allocations
explains the increase in its description.

This command gives the same table locally, against `main`:

```sh
make bench-compare BASE=main
```

## WASM performance check

On pull requests the `test` job loads the same page at `/gopuml/` with each
renderer. It makes three fresh Chrome visits per variant with the HTTP cache
disabled, a 40 Mbit/s download limit and 40 ms of latency. These are controlled
loopback measurements. Actual network conditions on GitHub Pages vary.

The cold sample starts at editor focus, immediately followed by entering
`Alice -> Bob : hello`. Two more samples start at input in the same tab, first
including the `tupadr3/font-awesome/server` sprite and then editing the
message text. Each sample ends when the new SVG is ready to download,
including any input debounce.
The check then downloads the SVG and compares it byte for byte with the
standalone render.

The report lists raw and gzip sizes (level 6 per file) for both bundles.
Transfer counts only the encoded renderer response bodies Chrome received,
including loaders and the catalog. Library channels are already compressed
and served as is. Browsing must fetch no renderer files. The plain edit must
fetch no channels and transfer fewer bytes with the playground renderer.
The second sprite edit must reuse the channels. Timings are informational.

The job summary shows each sample and the medians. The `wasm-perf` artifact
contains `report.md` and `samples.json`, including available results on failure.
To reproduce them in `.cache/wasm-perf/`, use a fresh checkout, the Go version
in `go.mod`, Node.js with npm and Chrome.

```sh
make wasm site SITE_OUT=dist/gopuml
(cd tools/site/testdata/browser && npm ci --ignore-scripts && npm run perf)
```

## License

MIT, see `LICENSE`. This project translates the MIT-licensed variant of
PlantUML v1.2026.9 (`net.sourceforge.plantuml:plantuml-mit`), (C) Copyright
2009-2024, Arnaud Roques. Every Go file names the upstream file it comes from
in its header. `NOTICE` lists the bundled assets (DejaVu fonts, themes, the
standard library) with their licenses, the parts of fdlibm the math functions
come from, the Go code that the binaries link, and the upstream components
that are not included.
