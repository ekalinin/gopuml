// SPDX-License-Identifier: MIT
// Provenance: original

package conformance

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type tree struct {
	t    *testing.T
	root string
}

func newTree(t *testing.T) tree { return tree{t, t.TempDir()} }

func (tr tree) write(rel string, data any) {
	tr.t.Helper()
	var b []byte
	switch v := data.(type) {
	case string:
		b = []byte(v)
	default:
		var err error
		if b, err = json.Marshal(v); err != nil {
			tr.t.Fatal(err)
		}
	}
	p := filepath.Join(tr.root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		tr.t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o644); err != nil {
		tr.t.Fatal(err)
	}
}

const svgHello = `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="50"><text>Alice</text><text>hello</text></svg>`

func sequenceMeta(id string, w, h int, extra ...RenderMeta) Meta {
	file := "block0-page0.svg"
	renders := append([]RenderMeta{{File: &file, Width: w, Height: h}}, extra...)
	return Meta{ID: id, Blocks: []BlockMeta{{Type: "SEQUENCE", Pages: 1, Renders: renders}}}
}

func newRunner(ref, act tree, known map[string]KnownDifference) *Runner {
	return &Runner{
		Reference: func(id string) string { return filepath.Join(ref.root, filepath.FromSlash(id)) },
		Actual:    act.root,
		Known:     known,
	}
}

func TestCompareDiagramPass(t *testing.T) {
	ref, act := newTree(t), newTree(t)
	txt := "block0-page0.atxt"
	ref.write("seq/a/meta.json", sequenceMeta("seq/a", 100, 50, RenderMeta{File: &txt}))
	ref.write("seq/a/block0-page0.svg", svgHello)
	ref.write("seq/a/block0-page0.atxt", "A -> B\n")
	act.write("seq/a/meta.json", sequenceMeta("seq/a", 102, 49, RenderMeta{File: &txt}))
	act.write("seq/a/block0-page0.svg", strings.Replace(svgHello, "<text>Alice</text><text>hello</text>", "<text>hello</text><text>Alice</text>", 1))
	act.write("seq/a/block0-page0.atxt", "A -> B   \n")

	res := newRunner(ref, act, nil).CompareDiagram(&Case{ID: "seq/a", Formats: []string{"svg", "txt"}})
	if res.Status() != StatusPass || res.Group != "sequence" {
		t.Fatalf("status %s group %s failures %v", res.Status(), res.Group, allFailures(&res))
	}
}

func TestCompareDiagramFailures(t *testing.T) {
	tests := []struct {
		name    string
		act     func(tr tree)
		wantErr string
	}{
		{"missing output tree", func(tree) {}, "reading output"},
		{"wrong text", func(tr tree) {
			tr.write("seq/a/meta.json", sequenceMeta("seq/a", 100, 50))
			tr.write("seq/a/block0-page0.svg", strings.Replace(svgHello, "hello", "bye", 1))
		}, `missing texts "hello"`},
		{"too wide", func(tr tree) {
			tr.write("seq/a/meta.json", sequenceMeta("seq/a", 100, 50))
			tr.write("seq/a/block0-page0.svg", strings.Replace(svgHello, `width="100"`, `width="120"`, 1))
		}, "width 120 is not within 5%"},
		{"metadata missing", func(tr tree) {
			tr.write("seq/a/meta.json", sequenceMeta("seq/a", 100, 50))
			tr.write("seq/a/block0-page0.svg", strings.Replace(svgHello, "</svg>", "<?plantuml-src abc?></svg>", 1))
		}, "plantuml-src metadata presence differs"},
		{"missing file", func(tr tree) {
			tr.write("seq/a/meta.json", sequenceMeta("seq/a", 100, 50))
		}, "reading output"},
		{"unexpected error", func(tr tree) {
			m := sequenceMeta("seq/a", 100, 50)
			m.Blocks[0].Error = &ErrorMeta{Line: 2}
			tr.write("seq/a/meta.json", m)
		}, "but the diagram failed at line 2"},
		{"block count", func(tr tree) {
			tr.write("seq/a/meta.json", Meta{ID: "seq/a"})
		}, "0 block(s), reference has 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ref, act := newTree(t), newTree(t)
			ref.write("seq/a/meta.json", sequenceMeta("seq/a", 100, 50))
			ref.write("seq/a/block0-page0.svg", svgHello)
			tt.act(act)
			res := newRunner(ref, act, nil).CompareDiagram(&Case{ID: "seq/a", Formats: []string{"svg"}})
			if res.Status() != StatusFail {
				t.Fatalf("status %s, want fail", res.Status())
			}
			if got := strings.Join(allFailures(&res), "; "); !strings.Contains(got, tt.wantErr) {
				t.Fatalf("failures %q do not contain %q", got, tt.wantErr)
			}
		})
	}
}

func TestCompareDiagramErrorLineAndCrashReport(t *testing.T) {
	ref, act := newTree(t), newTree(t)
	errMeta := Meta{ID: "e", Blocks: []BlockMeta{{Type: "ERROR", Pages: 1, Error: &ErrorMeta{Line: 3}}}}
	ref.write("e/meta.json", errMeta)
	act.write("e/meta.json", errMeta)
	if res := newRunner(ref, act, nil).CompareDiagram(&Case{ID: "e", Type: "sequence", Formats: []string{"svg"}}); res.Status() != StatusPass || res.Group != "sequence" {
		t.Fatalf("same error line: status %s group %s %v", res.Status(), res.Group, allFailures(&res))
	}

	crash := Meta{ID: "c", Blocks: []BlockMeta{{Type: "BPM", Pages: 1, Renders: []RenderMeta{{CrashReport: true, Status: 503}}}}}
	ref.write("c/meta.json", crash)
	act.write("c/meta.json", sequenceMeta("c", 10, 10))
	if res := newRunner(ref, act, nil).CompareDiagram(&Case{ID: "c", Formats: []string{"svg"}}); res.Status() != StatusFail {
		t.Fatal("a rendered diagram must not match a reference crash report")
	}
	act.write("c/meta.json", crash)
	if res := newRunner(ref, act, nil).CompareDiagram(&Case{ID: "c", Formats: []string{"svg"}}); res.Status() != StatusPass {
		t.Fatalf("crash report vs crash: %v", allFailures(&res))
	}
}

func TestKnownSizeDoesNotExcuseOtherFailures(t *testing.T) {
	const id = "seq/a"
	const svg = "seq/a/block0-page0.svg"
	const txt = "block0-page0.atxt"
	wide := strings.Replace(svgHello, `width="100"`, `width="120"`, 1)
	config := newTree(t)
	config.write("known.yaml", "- {id: seq/a, format: svg, kind: size, reason: layout}\n")
	known, err := LoadKnownDifferences(filepath.Join(config.root, "known.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		want string
	}{
		{"size alone", StatusKnown},
		{"missing text", StatusFail},
		{"other format", StatusFail},
		{"missing reference", StatusFail},
		{"missing output", StatusFail},
		{"crash", StatusFail},
		{"crash report", StatusFail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ref, act := newTree(t), newTree(t)
			m := sequenceMeta(id, 100, 50, RenderMeta{File: new(txt)})
			ref.write(id+"/meta.json", m)
			if tc.name != "missing reference" {
				ref.write(svg, svgHello)
			}
			ref.write(id+"/"+txt, "hello")
			act.write(id+"/"+txt, "hello")
			if tc.name != "missing output" {
				act.write(svg, wide)
			}
			switch tc.name {
			case "missing text":
				act.write(svg, strings.Replace(wide, "hello", "", 1))
			case "other format":
				act.write(id+"/"+txt, "wrong")
			case "crash":
				m.Crash = "panic"
			case "crash report":
				m.Blocks[0].Renders[0].CrashReport = true
			}
			act.write(id+"/meta.json", m)
			res := newRunner(ref, act, known).CompareDiagram(&Case{ID: id, Formats: []string{"svg", "txt"}})
			if got := res.Status(); got != tc.want {
				t.Fatalf("status %s, want %s: %v", got, tc.want, allFailures(&res))
			}
			if tc.name == "other format" {
				_, formats := Summarize([]CaseResult{res})
				if formats[0].Known != 1 || formats[1].Failed != 1 {
					t.Errorf("want known SVG and failed TXT: %+v", formats)
				}
			}
		})
	}
}

func TestKnownRejectionRequiresTypedCause(t *testing.T) {
	name := "block0-page0.atxt"
	c := &Case{ID: "a", Formats: []string{"txt"}}
	known := map[string]KnownDifference{"a": {ID: "a", Format: "txt", Kind: UnsupportedFormat}}
	ref, act := newTree(t), newTree(t)
	m := sequenceMeta("a", 100, 50)
	m.Blocks[0].Renders = []RenderMeta{{File: &name}}
	ref.write("a/meta.json", m)
	m.Blocks[0].Renders = nil
	m.Blocks[0].Rejected = map[string]string{name: UnsupportedFormat}
	check := func(want string) {
		t.Helper()
		act.write("a/meta.json", m)
		got := newRunner(ref, act, known).CompareDiagram(c)
		if got.Status() != want {
			t.Fatalf("status %s, want %s: %v", got.Status(), want, allFailures(&got))
		}
	}
	check(StatusFail) // Missing reference file.
	ref.write("a/"+name, "hello")
	check(StatusKnown)
	m.Blocks[0].Rejected = nil
	check(StatusFail) // No reason for the missing output.
	m.Blocks[0].Renders = []RenderMeta{{Status: 503}}
	check(StatusFail)
	m.Blocks[0].Renders = []RenderMeta{{File: &name}}
	act.write("a/"+name, "hello")
	check(StatusKnownPass)

	// A different diagnostic on the same line is a new failure.
	c.Formats = []string{"svg"}
	m = sequenceMeta("a", 100, 50)
	yaml := sequenceMeta("a", 100, 50)
	yaml.Blocks[0].Type = "YAML"
	ref.write("a/meta.json", yaml)
	ref.write("a/block0-page0.svg", svgHello)
	act.write("a/block0-page0.svg", svgHello)
	known["a"] = KnownDifference{ID: "a", Format: "svg", Kind: "error", Error: &ErrorMeta{Line: 2, Messages: []string{"Cannot load theme amiga"}}}
	m.Blocks[0].Type = "ERROR"
	m.Blocks[0].Error = &ErrorMeta{Line: 2, Messages: []string{"Cannot load theme amiga"}}
	check(StatusKnown)
	m.Blocks[0].Error.Messages[0] = "Syntax error"
	check(StatusFail)
	m.Blocks[0].Error.Messages[0] = "YAML diagrams are not supported yet"
	check(StatusFail)
}

func TestCompareDiagramPreprocAndKnown(t *testing.T) {
	ref, act := newTree(t), newTree(t)
	m := Meta{ID: "p", Blocks: []BlockMeta{{Type: "SEQUENCE", Pages: 1}}}
	ref.write("p/meta.json", m)
	act.write("p/meta.json", m)
	ref.write("p/block0.preproc", "@startuml\nA -> B\n@enduml\n")
	act.write("p/block0.preproc", "@startuml\nA -> C\n@enduml\n")
	known := map[string]KnownDifference{"p": {ID: "p", Format: "preproc", Kind: "text", Reason: "not yet", ResolvedBy: "later"}}
	res := newRunner(ref, act, known).CompareDiagram(&Case{ID: "p", Formats: []string{"preproc"}})
	if res.Status() != StatusKnown || res.FormatPassed("preproc") {
		t.Fatalf("status %s", res.Status())
	}
	act.write("p/block0.preproc", "@startuml\nA -> B\n@enduml\n")
	if res := newRunner(ref, act, known).CompareDiagram(&Case{ID: "p", Formats: []string{"preproc"}}); res.Status() != StatusKnownPass {
		t.Fatalf("status %s, want known-pass", res.Status())
	}
}

func TestSkippedComparisonKeepsException(t *testing.T) {
	ref, act := newTree(t), newTree(t)
	for _, tr := range []tree{ref, act} {
		tr.write("a/meta.json", sequenceMeta("a", 100, 50))
		tr.write("a/block0-page0.svg", svgHello)
	}
	c := &Case{ID: "a", Formats: []string{"svg", "png"}}
	for _, k := range []KnownDifference{
		{ID: "a", Format: "png", Kind: "size"},
		{ID: "a", Format: "svg", Kind: "ssim"},
	} {
		known := map[string]KnownDifference{"a": k}
		// Neither PNG references nor a rasterizer are available.
		res := newRunner(ref, act, known).CompareDiagram(c)
		if res.Status() != StatusPass || len(res.Formats) != 1 || res.Formats[0] != "svg" {
			t.Fatalf("%s/%s: status %s, formats %v", k.Format, k.Kind, res.Status(), res.Formats)
		}
		if got := obsoleteDifferences([]CaseResult{res}, known); len(got) > 0 {
			t.Errorf("skipped comparison marked obsolete: %v", got)
		}
	}
}

func TestCompareCLI(t *testing.T) {
	ref, act := newTree(t), newTree(t)
	rec := CLIRecord{Exit: 0, Files: []FileRecord{{Path: "a.svg", Stored: true}}}
	ref.write("cli/x/cli.json", rec)
	ref.write("cli/x/files/a.svg", svgHello)
	act.write("cli/x/cli.json", rec)
	act.write("cli/x/files/a.svg", svgHello)
	c := &CLICase{ID: "cli/x", Compare: []string{"exit", "files"}}
	if res := newRunner(ref, act, nil).CompareCLI(c); res.Status() != StatusPass {
		t.Fatalf("pass case: %v", allFailures(&res))
	}

	act.write("cli/x/cli.json", CLIRecord{Exit: 200, Files: []FileRecord{{Path: "b.svg"}}})
	res := newRunner(ref, act, nil).CompareCLI(c)
	got := strings.Join(allFailures(&res), "; ")
	for _, want := range []string{"exit status 200, reference 0", `created files ["b.svg"], reference ["a.svg"]`} {
		if !strings.Contains(got, want) {
			t.Errorf("failures %q do not contain %q", got, want)
		}
	}
}

func TestCompareHTTP(t *testing.T) {
	ref, act := newTree(t), newTree(t)
	rec := HTTPRecord{Status: 200, Headers: map[string]string{
		"Content-Type":             "image/svg+xml",
		"X-Plantuml-Diagram-Width": "100",
	}, Body: FileRecord{Path: "body.svg", Stored: true}}
	ref.write("h/x/http.json", rec)
	ref.write("h/x/body.svg", svgHello)
	rec.Headers = map[string]string{"Content-Type": "image/svg+xml", "X-Plantuml-Diagram-Width": "103"}
	act.write("h/x/http.json", rec)
	act.write("h/x/body.svg", svgHello)
	c := &HTTPCase{ID: "h/x", Compare: []string{"status", "headers", "body"}}
	if res := newRunner(ref, act, nil).CompareHTTP(c); res.Status() != StatusPass {
		t.Fatalf("pass case: %v", allFailures(&res))
	}
	rec.Status, rec.Headers["Content-Type"] = 400, "text/plain"
	act.write("h/x/http.json", rec)
	res := newRunner(ref, act, nil).CompareHTTP(c)
	got := strings.Join(allFailures(&res), "; ")
	for _, want := range []string{"status 400, reference 200", `header Content-Type "text/plain"`} {
		if !strings.Contains(got, want) {
			t.Errorf("failures %q do not contain %q", got, want)
		}
	}
}

func TestLoadKnownDifferences(t *testing.T) {
	tr := newTree(t)
	if m, err := LoadKnownDifferences(filepath.Join(tr.root, "missing.yaml")); err != nil || len(m) != 0 {
		t.Fatalf("missing file: %v %v", m, err)
	}
	const entry = "- id: a\n  format: svg\n  kind: size\n  reason: puma engine\n  resolvedBy: add-puma\n"
	tr.write("k.yaml", entry)
	m, err := LoadKnownDifferences(filepath.Join(tr.root, "k.yaml"))
	if err != nil || m["a"].ResolvedBy != "add-puma" {
		t.Fatalf("%v %v", m, err)
	}
	for _, bad := range []string{
		entry + entry, "- {id: a, reason: too broad}", entry + "  kinds: [text]\n",
		"- {id: a, format: svg, kind: size}", "- {id: a, format: svg, kind: error, reason: vague}",
		"- {id: a, format: svg, kind: missing, reason: vague}", "- {id: a, format: txt, kind: size, reason: layout}",
	} {
		tr.write("bad.yaml", bad)
		if _, err := LoadKnownDifferences(filepath.Join(tr.root, "bad.yaml")); err == nil {
			t.Errorf("accepted invalid exception %q", bad)
		}
	}
}

func TestWriteReport(t *testing.T) {
	results := []CaseResult{
		{ID: "s1", Group: "sequence", Formats: []string{"svg"}},
		{ID: "s2", Group: "sequence", Formats: []string{"svg", "txt"}},
		{ID: "c1", Group: "class", Formats: []string{"svg"}, Known: &KnownDifference{ID: "c1", Format: "svg", Kind: "size", Reason: "needs smetana", ResolvedBy: "add-smetana"}},
		{ID: "c2", Group: "class", Formats: []string{"svg"}, Known: &KnownDifference{ID: "c2", Format: "svg", Kind: "size", Reason: "old"}},
	}
	results[1].fail("txt", "line 1 differs")
	results[2].check("svg", "size", "", errors.New("too wide"))
	results[3].check("svg", "size", "", nil)
	groups, formats := Summarize(results)
	if len(groups) != 2 || groups[1].Name != "sequence" || groups[1].Passed != 1 || groups[1].Failed != 1 {
		t.Fatalf("groups = %+v", groups)
	}
	if formats[0].Name != "svg" || formats[0].Cases != 4 || formats[0].Passed != 3 || formats[0].Known != 1 {
		t.Fatalf("formats = %+v", formats)
	}
	known := map[string]KnownDifference{
		"c1": *results[2].Known, "c2": *results[3].Known,
		"deleted": {ID: "deleted", Format: "svg", Kind: "size"},
	}
	var b bytes.Buffer
	if err := WriteReport(&b, "go", results, obsoleteDifferences(results, known)); err != nil {
		t.Fatal(err)
	}
	report := b.String()
	for _, want := range []string{
		"Implementation under test: go",
		"| Parity | Acceptance |",
		"| sequence | 2 | 1 | 0 | 1 | 0 | 50.0% | 50.0% |",
		"| svg | 4 | 3 | 1 | 0 | 0 | 75.0% | 100.0% |",
		"- `s2`: txt: line 1 differs",
		"- `c1` (svg/size): needs smetana (resolved by add-smetana)",
		"## Obsolete known differences (2)",
		"- `c2`: svg/size now passes",
		"- `deleted`: case no longer exists",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}

func TestReportSupportedRates(t *testing.T) {
	var results []CaseResult
	for i := range 75 {
		id := fmt.Sprintf("state/%d", i)
		res := CaseResult{ID: id, Group: "state", Formats: []string{"svg"}}
		if i >= 49 {
			res.Known = &KnownDifference{ID: id, Format: "svg", Kind: "size", Reason: "layout"}
			res.check("svg", "size", "", errors.New("too wide"))
		}
		results = append(results, res)
	}
	results = append(results, CaseResult{ID: "other", Group: "other", Formats: []string{"svg", "txt"}, Unsupported: []string{"other"}})
	var b bytes.Buffer
	if err := WriteReport(&b, "go", results, nil); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"| state | 75 | 49 | 26 | 0 | 0 | 65.3% | 100.0% |",
		"| svg | 76 | 49 | 26 | 0 | 1 | 65.3% | 100.0% |",
		"| other | 1 | 0 | 0 | 0 | 1 | N/A | N/A |",
		"| txt | 1 | 0 | 0 | 0 | 1 | N/A | N/A |",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("report lacks %q", want)
		}
	}
}

func TestReportsUnsupported(t *testing.T) {
	notYet := func(msg string) *BlockMeta {
		return &BlockMeta{Type: "ERROR", Error: &ErrorMeta{Line: 1, Messages: []string{msg}}}
	}
	for _, tt := range []struct {
		name     string
		ref, act *BlockMeta
		want     bool
	}{
		{"state reported", &BlockMeta{Type: "STATE"}, notYet("state diagrams are not supported yet"), true},
		{"mindmap reported", &BlockMeta{Type: "MINDMAP"}, notYet("mindmap diagrams are not supported yet"), true},
		{"unknown directive", &BlockMeta{Type: "GANTT"}, &BlockMeta{Type: "OTHER"}, true},
		{"legacy activity", &BlockMeta{Type: "ACTIVITY"}, notYet("legacy activity diagrams are not supported yet"), true},
		{"activity v3 must render", &BlockMeta{Type: "ACTIVITY"}, notYet("state diagrams are not supported yet"), false},
		{"sequence must render", &BlockMeta{Type: "SEQUENCE"}, notYet("timing diagrams are not supported yet"), false},
		{"class must render", &BlockMeta{Type: "CLASS"}, &BlockMeta{Type: "OTHER"}, false},
		{"wrong output", &BlockMeta{Type: "STATE"}, &BlockMeta{Type: "SEQUENCE"}, false},
		{"syntax error is not unsupported", &BlockMeta{Type: "STATE"}, notYet("Syntax Error?"), false},
		{"reference error compares", &BlockMeta{Type: "ERROR", Error: &ErrorMeta{Line: 2}}, notYet("state diagrams are not supported yet"), false},
	} {
		if got := reportsUnsupported(tt.ref, tt.act, ""); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestReportsUnsupportedReferenceError(t *testing.T) {
	ref := &BlockMeta{Type: "ERROR", Error: &ErrorMeta{Line: 3, Messages: []string{"Bad range"}}}
	act := &BlockMeta{Type: "ERROR", Error: &ErrorMeta{Line: 1, Messages: []string{"packetdiag diagrams are not supported yet"}}}
	if !reportsUnsupported(ref, act, "packet") {
		t.Error("an upstream packet error with a not-supported-yet error is not counted")
	}
	if reportsUnsupported(ref, act, "sequence") {
		t.Error("a sequence case must match the reference error")
	}
}

func TestGroupOf(t *testing.T) {
	meta := func(typ string) *Meta { return &Meta{Blocks: []BlockMeta{{Type: typ}}} }
	for _, tc := range []struct {
		c    *Case
		ref  *Meta
		want string
	}{
		{&Case{Type: "sequence"}, meta("SEQUENCE"), "sequence"},
		{&Case{Type: "dot"}, meta("ERROR"), "dot"},
		{&Case{Type: "dot"}, meta("OTHER"), "dot"},
		{&Case{}, meta("OTHER"), "other"},
		{&Case{Type: "dot"}, &Meta{}, "none"},
		{&Case{Type: "dot"}, &Meta{Crash: "boom"}, "crash"},
	} {
		if got := groupOf(tc.c, tc.ref); got != tc.want {
			t.Errorf("groupOf(%q, %+v) = %q, want %q", tc.c.Type, tc.ref, got, tc.want)
		}
	}
}
