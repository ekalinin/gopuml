// SPDX-License-Identifier: MIT
// Provenance: original

//go:build !js

package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/ekalinin/gopuml"
)

var (
	buildOnce sync.Once
	buildDir  string
	buildErr  error
)

// build compiles the module and copies the loader files into a temporary
// directory, as make wasm does in dist/wasm.
func build(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	buildOnce.Do(func() {
		buildDir, buildErr = os.MkdirTemp("", "plantuml-wasm")
		if buildErr != nil {
			return
		}
		cmd := exec.Command("go", "build", "-o", filepath.Join(buildDir, "plantuml.wasm"), ".")
		cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
		if out, err := cmd.CombinedOutput(); err != nil {
			buildErr = errors.New(string(out))
			return
		}
		for src, dst := range map[string]string{
			filepath.Join(runtime.GOROOT(), "lib", "wasm", "wasm_exec.js"): "wasm_exec.js",
			"plantuml.mjs": "plantuml.mjs",
		} {
			data, err := os.ReadFile(src)
			if err != nil {
				buildErr = err
				return
			}
			if err := os.WriteFile(filepath.Join(buildDir, dst), data, 0o644); err != nil {
				buildErr = err
				return
			}
		}
	})
	if buildErr != nil {
		t.Fatal(buildErr)
	}
	return buildDir
}

func TestMain(m *testing.M) {
	code := m.Run()
	if buildDir != "" {
		os.RemoveAll(buildDir)
	}
	os.Exit(code)
}

// jsResult holds text as a string and PNG bytes as base64.
type jsResult struct {
	Data        *string `json:"data"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	Description string  `json:"description"`
	Error       *struct {
		Kind    string `json:"kind"`
		Message string `json:"message"`
		Line    int    `json:"line"`
	} `json:"error"`
}

// renderInNode loads the module with the ES module loader in Node.js and
// renders source with options.
func renderInNode(t *testing.T, source string, options map[string]any) jsResult {
	t.Helper()
	dir := build(t)
	input, _ := json.Marshal(map[string]any{"source": source, "options": options})
	script := `import { load } from './plantuml.mjs';
const { source, options } = JSON.parse(process.argv[2]);
// A file given as {"base64": ...} is passed as its bytes.
for (const [name, value] of Object.entries(options?.files ?? {}))
  if (typeof value === 'object') options.files[name] = new Uint8Array(Buffer.from(value.base64, 'base64'));
const plantuml = await load();
const r = await plantuml.render(source, options);
if (r.data !== null)
  r.data = options?.format === 'png' ? Buffer.from(r.data).toString('base64') : new TextDecoder().decode(r.data);
console.log(JSON.stringify(r));
process.exit(0);
`
	if err := os.WriteFile(filepath.Join(dir, "run.mjs"), []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("node", "run.mjs", string(input))
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		var stderr string
		if ee, ok := errors.AsType[*exec.ExitError](err); ok {
			stderr = string(ee.Stderr)
		}
		t.Fatalf("node: %v\n%s", err, stderr)
	}
	var r jsResult
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatalf("result %q: %v", out, err)
	}
	return r
}

func TestWasmBuildProducesModule(t *testing.T) {
	// Spec scenario "Build produces the module".
	dir := build(t)
	for _, f := range []string{"plantuml.wasm", "wasm_exec.js", "plantuml.mjs"} {
		if st, err := os.Stat(filepath.Join(dir, f)); err != nil || st.Size() == 0 {
			t.Errorf("%s: %v", f, err)
		}
	}
	// The loader runs the module and the API answers.
	r := renderInNode(t, "no diagram here", nil)
	if r.Error == nil || r.Error.Kind != "no-diagram" {
		t.Errorf("render without a diagram: %+v", r.Error)
	}
}

func TestWasmRenderMatchesNative(t *testing.T) {
	// Spec scenario "Render in a browser".
	src := "@startuml\nAlice -> Bob : hello\n@enduml\n"
	native, err := gopuml.Render(context.Background(), src, &gopuml.Options{SecurityProfile: "SANDBOX"})
	if errors.Is(err, gopuml.ErrUnsupportedDiagram) {
		t.Skip("sequence diagrams are not drawn yet (task 8.8)")
	}
	if err != nil {
		t.Fatal(err)
	}
	r := renderInNode(t, src, map[string]any{"format": "svg"})
	if r.Error != nil || r.Data == nil || *r.Data != string(native.Data) || r.Width != native.Width || r.Height != native.Height {
		t.Errorf("WASM result differs from native: error %+v, %dx%d", r.Error, r.Width, r.Height)
	}
}

func TestWasmStdlibInclude(t *testing.T) {
	// Spec scenario "Standard library include": the include resolves from
	// the embedded standard library, without host files, in the SANDBOX
	// profile.
	src := "@startuml\n!include <tupadr3/font-awesome/server>\nAlice -> Bob : <$server> hi\n@enduml\n"
	native, err := gopuml.Render(context.Background(), src, &gopuml.Options{SecurityProfile: "SANDBOX"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(native.Data), "<image ") {
		t.Fatalf("native render draws no sprite: %s", native.Data)
	}
	r := renderInNode(t, src, map[string]any{"format": "svg"})
	if r.Error != nil || r.Data == nil || *r.Data != string(native.Data) || r.Width != native.Width || r.Height != native.Height {
		t.Errorf("WASM result differs from native: error %+v, %dx%d", r.Error, r.Width, r.Height)
	}
}

func TestWasmHostSuppliedInclude(t *testing.T) {
	// Spec scenario "Include supplied by the host": the include resolves from
	// the files of the options, in the SANDBOX profile.
	src := "@startuml\n!include style.iuml\nAlice -> Bob : $GREETING\n@enduml\n"
	files := map[string]any{"style.iuml": "!$GREETING = \"hello\"\n"}
	r := renderInNode(t, src, map[string]any{"format": "svg", "files": files})
	if r.Error != nil && r.Error.Kind != "unsupported-diagram" {
		t.Fatalf("with the file: %+v", r.Error)
	}
	if r.Error == nil && !strings.Contains(*r.Data, "hello") {
		t.Errorf("the included variable is not used: %s", *r.Data)
	}
	r = renderInNode(t, src, map[string]any{"format": "svg"})
	if r.Error == nil || r.Error.Kind != "syntax" || r.Error.Line != 2 || !strings.Contains(r.Error.Message, "style.iuml") {
		t.Errorf("without the file: %+v", r.Error)
	}
	r = renderInNode(t, strings.Replace(src, "style.iuml", "https://example.invalid/style.iuml", 1), nil)
	if r.Error == nil || r.Error.Kind != "access-denied" || r.Error.Line != 2 || r.Data == nil || !strings.Contains(*r.Data, "Cannot open URL") {
		t.Errorf("denied URL: %+v", r.Error)
	}
}

func TestWasmHostSuppliedArchive(t *testing.T) {
	// An archive given as a Uint8Array in the files of the options is
	// imported, and its entries are included.
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, err := w.Create("lib/part.iuml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("!$GREETING = \"hello\"\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	src := "@startuml\n!import archive.zip\n!include lib/part.iuml\nAlice -> Bob : $GREETING\n@enduml\n"
	files := map[string]any{"archive.zip": map[string]any{"base64": base64.StdEncoding.EncodeToString(buf.Bytes())}}
	r := renderInNode(t, src, map[string]any{"format": "svg", "files": files})
	if r.Error != nil {
		t.Fatalf("with the archive: %+v", r.Error)
	}
	if !strings.Contains(*r.Data, "hello") {
		t.Errorf("the variable of the archive entry is not used: %s", *r.Data)
	}
}

// renderMatchesNative renders a graph-based diagram in the WASM build and
// checks that the result equals the native library's, both laid out by the
// built-in engine (spec wasm-build "Diagram support without Graphviz").
func renderMatchesNative(t *testing.T, src string) {
	t.Helper()
	t.Setenv("GRAPHVIZ_DOT", "")
	native, err := gopuml.Render(context.Background(), src, &gopuml.Options{SecurityProfile: "SANDBOX"})
	if err != nil {
		t.Fatal(err)
	}
	r := renderInNode(t, src, map[string]any{"format": "svg"})
	if r.Error != nil || r.Data == nil || *r.Data != string(native.Data) || r.Width != native.Width || r.Height != native.Height {
		t.Errorf("WASM result differs from native: error %+v, %dx%d", r.Error, r.Width, r.Height)
	}
}

func TestWasmClassDiagram(t *testing.T) {
	// Spec scenario "Class diagram in WASM".
	renderMatchesNative(t, "@startuml\nclass A\nclass B\nA --> B\n@enduml\n")
}

func TestWasmClassAndActivityTXT(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"class-detected", "@startuml\nclass Order\nOrder --> Customer\n@enduml\n"},
		{"activity-detected", "@startuml\nstart\n:Read input;\nstop\n@enduml\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want, err := os.ReadFile("../../testdata/conformance/reference/diagram-source/" + tc.name + "/block0-page0.atxt")
			if err != nil {
				t.Fatal(err)
			}
			r := renderInNode(t, tc.src, map[string]any{"format": "txt"})
			if r.Error != nil || r.Data == nil {
				t.Fatalf("WASM TXT returned data %v, error %+v", r.Data != nil, r.Error)
			}
			if *r.Data != string(want) {
				t.Errorf("WASM TXT %q, want %q", *r.Data, want)
			}
			r = renderInNode(t, tc.src, map[string]any{"format": "utxt"})
			if r.Error == nil || r.Error.Kind != "unsupported-format" || r.Data != nil {
				t.Errorf("WASM UTXT returned data %v, error %+v", r.Data != nil, r.Error)
			}
		})
	}
}

func TestWasmDescriptionDiagram(t *testing.T) {
	// Spec scenario "Description diagram in WASM".
	renderMatchesNative(t, "@startuml\nnode Server\ndatabase Orders\nServer --> Orders\n@enduml\n")
}

func TestWasmArchimateSprites(t *testing.T) {
	// The internal sprites of the jar are embedded in the module too.
	renderMatchesNative(t, "@startuml\narchimate #Business \"Customer\" <<business-actor>> as c\n"+
		"rectangle \"<$archimate/actor> Actor\" as r\nc --> r\n@enduml\n")
}

func TestWasmStateDiagram(t *testing.T) {
	// Spec scenario "State diagram in WASM".
	renderMatchesNative(t, "@startuml\n[*] --> Idle\nstate Active {\n[*] --> Running\n}\nIdle --> Active\n@enduml\n")
}

func TestWasmLegacyActivityDiagram(t *testing.T) {
	// Spec scenario "Legacy activity diagram in WASM".
	renderMatchesNative(t, "@startuml\n(*) --> \"First step\"\n\"First step\" --> (*)\n@enduml\n")
}

func TestWasmPacketDiagram(t *testing.T) {
	// Spec scenario "Packet diagram in WASM": packet diagrams have a
	// built-in layout, so the WASM build draws them as the native build.
	src := "@startpacketdiag\n0-7: Source Port\n8-15: Destination Port\n@endpacketdiag\n"
	native, err := gopuml.Render(context.Background(), src, &gopuml.Options{SecurityProfile: "SANDBOX"})
	if err != nil {
		t.Fatal(err)
	}
	r := renderInNode(t, src, map[string]any{"format": "svg"})
	if r.Error != nil || r.Data == nil || *r.Data != string(native.Data) || r.Width != native.Width || r.Height != native.Height {
		t.Errorf("WASM result differs from native: error %+v, %dx%d", r.Error, r.Width, r.Height)
	}
}

func TestWasmGanttDiagram(t *testing.T) {
	// Spec scenario "Gantt diagram in WASM": gantt diagrams have a built-in
	// layout, so the WASM build draws them as the native build.
	src := "@startgantt\nProject starts 2020-01-06\n[Prototype design] lasts 13 days\n" +
		"[Test prototype] lasts 4 days\n[Test prototype] starts at [Prototype design]'s end\n@endgantt\n"
	native, err := gopuml.Render(context.Background(), src, &gopuml.Options{SecurityProfile: "SANDBOX"})
	if err != nil {
		t.Fatal(err)
	}
	r := renderInNode(t, src, map[string]any{"format": "svg"})
	if r.Error != nil || r.Data == nil || *r.Data != string(native.Data) || r.Width != native.Width || r.Height != native.Height {
		t.Errorf("WASM result differs from native: error %+v, %dx%d", r.Error, r.Width, r.Height)
	}
}

func TestWasmMindMapDiagram(t *testing.T) {
	// Spec scenario "Mindmap diagram in WASM": mindmap diagrams have a
	// built-in layout, so the WASM build draws them as the native build.
	src := "@startmindmap\n* root\n** a\n*** a1\n** b\nleft side\n** c\n@endmindmap\n"
	native, err := gopuml.Render(context.Background(), src, &gopuml.Options{SecurityProfile: "SANDBOX"})
	if err != nil {
		t.Fatal(err)
	}
	r := renderInNode(t, src, map[string]any{"format": "svg"})
	if r.Error != nil || r.Data == nil || *r.Data != string(native.Data) || r.Width != native.Width || r.Height != native.Height {
		t.Errorf("WASM result differs from native: error %+v, %dx%d", r.Error, r.Width, r.Height)
	}
}

func TestWasmWBSDiagram(t *testing.T) {
	// Spec scenario "WBS diagram in WASM": WBS diagrams have a built-in
	// layout, so the WASM build draws them as the native build.
	src := "@startwbs\n* root\n**(x) a\n*** a1\n***< a2\n**(y) b\nx -> y\n@endwbs\n"
	native, err := gopuml.Render(context.Background(), src, &gopuml.Options{SecurityProfile: "SANDBOX"})
	if err != nil {
		t.Fatal(err)
	}
	r := renderInNode(t, src, map[string]any{"format": "svg"})
	if r.Error != nil || r.Data == nil || *r.Data != string(native.Data) || r.Width != native.Width || r.Height != native.Height {
		t.Errorf("WASM result differs from native: error %+v, %dx%d", r.Error, r.Width, r.Height)
	}
}

func TestWasmTimingDiagram(t *testing.T) {
	// Spec scenario "Timing diagram in WASM": timing diagrams have a
	// built-in layout, so the WASM build draws them as the native build.
	src := "@startuml\nrobust \"Web Browser\" as WB\nconcise \"Web User\" as WU\n@0\nWU is Idle\nWB is Idle\n" +
		"@100\nWU is Waiting\nWB is Processing\nWU -> WB : URL\n@enduml\n"
	native, err := gopuml.Render(context.Background(), src, &gopuml.Options{SecurityProfile: "SANDBOX"})
	if err != nil {
		t.Fatal(err)
	}
	r := renderInNode(t, src, map[string]any{"format": "svg"})
	if r.Error != nil || r.Data == nil || *r.Data != string(native.Data) || r.Width != native.Width || r.Height != native.Height {
		t.Errorf("WASM result differs from native: error %+v, %dx%d", r.Error, r.Width, r.Height)
	}
}

func TestWasmSaltDiagram(t *testing.T) {
	// Spec scenario "Salt diagram in WASM": salt diagrams have a built-in
	// layout, so the WASM build draws them as the native build.
	src := "@startsalt\n{\nLogin    | \"MyName   \"\nPassword | \"****     \"\n[Cancel] | [  OK   ]\n" +
		"^Pick^^ a^^ b^\n}\n@endsalt\n"
	native, err := gopuml.Render(context.Background(), src, &gopuml.Options{SecurityProfile: "SANDBOX"})
	if err != nil {
		t.Fatal(err)
	}
	r := renderInNode(t, src, map[string]any{"format": "svg"})
	if r.Error != nil || r.Data == nil || *r.Data != string(native.Data) || r.Width != native.Width || r.Height != native.Height {
		t.Errorf("WASM result differs from native: error %+v, %dx%d", r.Error, r.Width, r.Height)
	}
}

func TestWasmChenDiagram(t *testing.T) {
	// Spec scenario "Chen diagram in WASM".
	renderMatchesNative(t, "@startchen\nentity CUSTOMER {\n  Number <<key>>\n}\nrelationship RENTED_TO {\n}\n"+
		"RENTED_TO -1- CUSTOMER\n@endchen\n")
}

func TestWasmJSONDiagram(t *testing.T) {
	// Spec scenario "JSON diagram in WASM": gogv lays the boxes out in every
	// build, so the WASM build draws them as the native build.
	renderMatchesNative(t, "@startjson\n{\"a\": {\"b\": 1}}\n@endjson\n")
}

func TestWasmYAMLDiagram(t *testing.T) {
	// Spec scenario "YAML diagram in WASM".
	renderMatchesNative(t, "@startyaml\na:\n  b: 1\n@endyaml\n")
}

func TestWasmHCLDiagram(t *testing.T) {
	// Spec scenario "HCL diagram in WASM".
	renderMatchesNative(t, "@starthcl\na {\n  b = \"c\"\n}\n@endhcl\n")
}

func TestWasmDotDiagram(t *testing.T) {
	t.Setenv("GRAPHVIZ_DOT", "")
	// Spec scenario "Dot diagram in WASM": in the SANDBOX profile, the SVG
	// is upstream's suppressed-feature document, as in the native build.
	src := "@startdot\ndigraph G {\na -> b\n}\n@enddot\n"
	renderMatchesNative(t, src)
	r := renderInNode(t, src, map[string]any{"format": "svg"})
	if r.Data == nil || !strings.Contains(*r.Data, ">This feature has been suppressed</text>") {
		t.Errorf("WASM result is not the suppressed-feature document: %+v", r)
	}
	native, err := gopuml.Render(t.Context(), src, &gopuml.Options{Format: gopuml.PNG, SecurityProfile: "SANDBOX"})
	if err != nil {
		t.Fatal(err)
	}
	r = renderInNode(t, src, map[string]any{"format": "png"})
	if r.Error != nil || r.Data == nil || *r.Data != base64.StdEncoding.EncodeToString(native.Data) || r.Width != native.Width || r.Height != native.Height {
		t.Errorf("WASM PNG differs from native: error %+v, %dx%d", r.Error, r.Width, r.Height)
	}
	r = renderInNode(t, "@startdot\ndigraph G {\na ->\n}\n@enddot\n", map[string]any{"format": "png"})
	if r.Error == nil || r.Error.Kind != "graphviz-failed" || r.Data == nil || r.Width != 181 || r.Height != 26 {
		t.Errorf("WASM PNG for invalid DOT: error %+v, %dx%d", r.Error, r.Width, r.Height)
	}
}
