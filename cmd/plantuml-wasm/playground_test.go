// SPDX-License-Identifier: MIT
// Provenance: original

//go:build !js

package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runNode runs an ES module script in Node.js from dir and decodes the JSON
// it prints into v. The script imports the playground of the landing page
// as PLAYGROUND.
func runNode(t *testing.T, dir, script string, v any) {
	t.Helper()
	playground, err := filepath.Abs(filepath.Join("..", "..", "site", "playground.mjs"))
	if err != nil {
		t.Fatal(err)
	}
	script = strings.ReplaceAll(script, "PLAYGROUND", "file://"+filepath.ToSlash(playground))
	name := filepath.Join(dir, "playground-run.mjs")
	if err := os.WriteFile(name, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("node", name)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		var stderr string
		if ee, ok := errors.AsType[*exec.ExitError](err); ok {
			stderr = string(ee.Stderr)
		}
		t.Fatalf("node: %v\n%s", err, stderr)
	}
	if err := json.Unmarshal(out, v); err != nil {
		t.Fatalf("output %q: %v", out, err)
	}
}

// playgroundResult is a render result of the playground, with the start of
// its SVG.
type playgroundResult struct {
	SVG         string `json:"svg"`
	Type        string `json:"type"`
	DiagramType string `json:"diagramType"`
	Error       *struct {
		Kind    string `json:"kind"`
		Message string `json:"message"`
		Line    int    `json:"line"`
		Text    string `json:"text"`
	} `json:"error"`
}

func TestPlayground(t *testing.T) {
	// Spec scenarios "Sequence diagram", "Syntax error", "Graph-based
	// diagram", "Example diagram", "Choose an example by diagram type"
	// and "Download" of landing-page, with the
	// module of this build. The browser tests in tools/site/testdata/browser exercise the page.
	dir := filepath.Join(t.TempDir(), "gopuml")
	assemble := exec.CommandContext(t.Context(), "go", "run", "../../tools/site", "-src", "../../site", "-root", "../..", "-wasm", build(t), "-out", dir)
	if output, err := assemble.CombinedOutput(); err != nil {
		t.Fatalf("assemble playground: %v\n%s", err, output)
	}
	script := `import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { load } from './wasm/plantuml.mjs';
import { createPlayground, examples, download } from './playground.mjs';
import { examples as sources } from 'PLAYGROUND';
const pg = createPlayground(load);
const show = async (r) => {
  const svg = r.svg ? await r.svg.text() : '';
  return {
    svg: svg.slice(0, 5),
    type: r.svg ? r.svg.type : '',
    diagramType: svg.match(/data-diagram-type="([^"]+)"/)?.[1] ?? '',
    error: r.error,
  };
};
const out = { examples: {} };
assert.deepEqual(examples.map(({name, source}) => ({name, source})), sources);
for (const { name, source, preview } of examples) {
  const result = await pg.render(source);
  const bytes = await readFile(new URL(preview, import.meta.url));
  assert.deepEqual(bytes, Buffer.from(await result.svg.arrayBuffer()), name);
  out.examples[name] = await show(result);
}
const sequence = await pg.render('@startuml\nAlice -> Bob : hello\n@enduml\n');
out.sequence = await show(sequence);
const syntax = await pg.render('@startuml\nAlice -> Bob : hello\nthis is not a valid line ->>>\n@enduml\n');
out.syntax = await show(syntax);
out.graph = await show(await pg.render('@startuml\nclass A\nclass B\nA --> B\n@enduml\n'));
const file = download(sequence);
out.download = { filename: file.filename, type: file.blob.type, svg: (await file.blob.text()).slice(0, 5) };
out.downloadError = download(syntax);
out.status = pg.status;
console.log(JSON.stringify(out));
process.exit(0);
`
	var out struct {
		Examples      map[string]playgroundResult `json:"examples"`
		Sequence      playgroundResult            `json:"sequence"`
		Syntax        playgroundResult            `json:"syntax"`
		Graph         playgroundResult            `json:"graph"`
		Download      struct{ Filename, Type, SVG string }
		DownloadError any    `json:"downloadError"`
		Status        string `json:"status"`
	}
	runNode(t, dir, script, &out)

	for name, want := range map[string]string{
		"Sequence diagram":                           "SEQUENCE",
		"Sequence diagram with groups and notes":     "SEQUENCE",
		"Activity diagram":                           "ACTIVITY",
		"Activity diagram with swimlanes and a loop": "ACTIVITY",
		"Activity diagram (legacy syntax)":           "ACTIVITY",
		"Class diagram":                              "CLASS",
		"Object diagram":                             "CLASS",
		"Use case diagram":                           "DESCRIPTION",
		"Component diagram":                          "DESCRIPTION",
		"Deployment diagram":                         "DESCRIPTION",
		"ArchiMate diagram":                          "DESCRIPTION",
		"State diagram":                              "STATE",
		"Packet diagram":                             "PACKET",
		"Gantt chart":                                "GANTT",
		"Mind map":                                   "MINDMAP",
		"Work breakdown structure (WBS)":             "WBS",
		"Timing diagram":                             "TIMING",
		"Salt wireframe":                             "SALT",
		"Entity-relationship diagram (Chen)":         "CHEN_EER",
		"JSON diagram":                               "JSON",
		"YAML diagram":                               "YAML",
		"HCL diagram":                                "HCL",
	} {
		if r, ok := out.Examples[name]; !ok {
			t.Errorf("missing playground example %q", name)
		} else if r.DiagramType != want {
			t.Errorf("example %q: SVG diagram type %q, want %q", name, r.DiagramType, want)
		}
	}
	for name, r := range out.Examples {
		if r.Error != nil || r.SVG != "<svg " || r.DiagramType == "" {
			t.Errorf("example %q: error %+v, svg %q, diagram type %q", name, r.Error, r.SVG, r.DiagramType)
		}
	}
	if r := out.Sequence; r.Error != nil || r.SVG != "<svg " || r.Type != "image/svg+xml" {
		t.Errorf("sequence: error %+v, svg %q, type %q", r.Error, r.SVG, r.Type)
	}
	if r := out.Syntax; r.Error == nil || r.Error.Line != 3 || !strings.Contains(r.Error.Text, "line 3") || r.SVG != "<svg " {
		t.Errorf("syntax error: error %+v, error image %q", r.Error, r.SVG)
	}
	if r := out.Graph; r.Error != nil || r.SVG != "<svg " || r.Type != "image/svg+xml" {
		t.Errorf("class diagram: error %+v, svg %q, type %q", r.Error, r.SVG, r.Type)
	}
	if d := out.Download; d.Filename != "diagram.svg" || d.Type != "image/svg+xml" || d.SVG != "<svg " {
		t.Errorf("download: %+v", d)
	}
	if out.DownloadError != nil {
		t.Errorf("download of an error: %v, want nothing", out.DownloadError)
	}
	if out.Status != "ready" {
		t.Errorf("status %q, want ready", out.Status)
	}
}

func TestPlaygroundLoading(t *testing.T) {
	// Spec scenarios "Reading the top of the page" and "Module not
	// available" of landing-page, with fake loaders: nothing is loaded
	// before the playground is activated, a failed load is reported, and
	// only the latest render is kept.
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	script := `import { createPlayground, describe } from 'PLAYGROUND';
const out = {};
let loads = 0;
const fake = {
  render: (source) => new Promise((resolve) => setTimeout(() => resolve({
    data: new TextEncoder().encode('<svg>' + source + '</svg>'), error: null, width: 1, height: 1,
  }), source === 'slow' ? 50 : 0)),
};
const pg = createPlayground(async () => { loads++; return fake; });
out.before = { loads, status: pg.status };
const first = pg.activate();
out.loading = pg.status;
await Promise.all([first, pg.activate()]);
out.after = { loads, status: pg.status };
const [slow, fast] = await Promise.all([pg.render('slow'), pg.render('fast')]);
out.slow = slow;
out.fast = fast && await fast.svg.text();

const failing = createPlayground(async () => { throw new Error('404 plantuml.wasm'); });
out.failed = await failing.activate().then(() => 'loaded', (e) => e.message);
out.failedStatus = failing.status;
out.failedRender = await failing.render('x').then(() => 'rendered', (e) => e.message);

out.describe = [
  describe({ message: 'plantuml: line 3: Syntax Error?', line: 3 }),
  describe({ message: 'Syntax Error?', line: 2 }),
  describe({ message: 'graph layout is not available in this build' }),
];
console.log(JSON.stringify(out));
process.exit(0);
`
	var out struct {
		Before struct {
			Loads  int
			Status string
		}
		Loading string
		After   struct {
			Loads  int
			Status string
		}
		Slow         any
		Fast         string
		Failed       string
		FailedStatus string   `json:"failedStatus"`
		FailedRender string   `json:"failedRender"`
		Describe     []string `json:"describe"`
	}
	runNode(t, t.TempDir(), script, &out)

	if out.Before.Loads != 0 || out.Before.Status != "idle" {
		t.Errorf("before activation: %+v, want no load", out.Before)
	}
	if out.Loading != "loading" {
		t.Errorf("status while loading: %q", out.Loading)
	}
	if out.After.Loads != 1 || out.After.Status != "ready" {
		t.Errorf("after two activations: %+v, want one load", out.After)
	}
	if out.Slow != nil || out.Fast != "<svg>fast</svg>" {
		t.Errorf("out-of-order renders: slow %v, fast %q; want only the latest", out.Slow, out.Fast)
	}
	if out.Failed != "404 plantuml.wasm" || out.FailedStatus != "failed" || out.FailedRender != "404 plantuml.wasm" {
		t.Errorf("failed load: %q, status %q, render %q", out.Failed, out.FailedStatus, out.FailedRender)
	}
	want := []string{"plantuml: line 3: Syntax Error?", "Line 2: Syntax Error?", "graph layout is not available in this build"}
	if strings.Join(out.Describe, "\n") != strings.Join(want, "\n") {
		t.Errorf("describe: %q, want %q", out.Describe, want)
	}
}
