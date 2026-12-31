// SPDX-License-Identifier: MIT
// Provenance: original

package gopuml

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/ekalinin/gopuml/internal/conformance"
)

const seqSource = "@startuml\nAlice -> Bob : hello\n@enduml\n"

func TestRenderSVG(t *testing.T) {
	// Spec scenario "Render to SVG".
	res, err := Render(context.Background(), seqSource, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := xml.Unmarshal(res.Data, new(struct{})); err != nil {
		t.Fatalf("not well-formed XML: %v", err)
	}
	if !bytes.HasPrefix(res.Data, []byte("<svg ")) || !bytes.Contains(res.Data, []byte(">hello</text>")) {
		t.Errorf("unexpected SVG: %.200s", res.Data)
	}
	// The size upstream reports for this diagram (X-PlantUML-Diagram-Width
	// and -Height of the reference server); the SVG declares 120x130.
	if res.Width != 119 || res.Height != 129 {
		t.Errorf("size %dx%d, want 119x129", res.Width, res.Height)
	}
	if res.Description != "(2 participants)" || res.Pages != 1 || res.Diagrams != 1 {
		t.Errorf("metadata %+v", res)
	}
}

func TestHandwrittenOptionPerBlock(t *testing.T) {
	const enabled = "@startuml\n!option handwritten true\nA -> B\n@enduml\n"
	const disabled = "@startuml\n!option handwritten false\nA -> B\n@enduml\n"
	const plain = "@startuml\nA -> B\n@enduml\n"
	blocks, err := Inspect(t.Context(), enabled+plain+disabled, nil)
	if err != nil || len(blocks) != 3 {
		t.Fatalf("Inspect: %d blocks, error %v", len(blocks), err)
	}
	// Omit the source so that only the drawing affects the comparison.
	draw := func(index int) []byte {
		t.Helper()
		var buf bytes.Buffer
		if _, err := blocks[index].Render(t.Context(), &buf, 0, &Options{Format: PNG, NoMetadata: true}); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	hand, normal := draw(0), draw(1)
	if bytes.Equal(hand, normal) || !bytes.Equal(normal, draw(2)) {
		t.Error("only the first block should have handwritten outlines")
	}
	if !bytes.Equal(hand, draw(0)) {
		t.Error("handwritten outlines changed on repeat rendering")
	}
}

func TestRenderSelectDiagram(t *testing.T) {
	// Spec scenario "Select the second diagram".
	src := seqSource + "@startuml\nCarol -> Dave : second\nnewpage\nDave -> Carol : page 2\n@enduml\n"
	res, err := Render(context.Background(), src, &Options{Diagram: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(res.Data, []byte(">second</text>")) || bytes.Contains(res.Data, []byte(">hello</text>")) {
		t.Errorf("diagram 1 not selected: %.300s", res.Data)
	}
	if res.Diagrams != 2 || res.Pages != 2 {
		t.Errorf("diagrams %d pages %d, want 2 and 2", res.Diagrams, res.Pages)
	}
	res, err = Render(context.Background(), src, &Options{Diagram: 1, Page: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(res.Data, []byte(">page 2</text>")) {
		t.Errorf("page 1 not selected: %.300s", res.Data)
	}

	src = "@startdef(id=d)\nA -> B : def\n@enddef\n" +
		"@startuml\n!includedef d\n@enduml\n" +
		"@startuml\n!include <tupadr3/font-awesome/server>\nA -> B : <$server>\n@enduml\n"
	res, err = Render(t.Context(), src, &Options{Diagram: 1})
	if err != nil {
		t.Fatal(err)
	}
	if res.Diagrams != 3 || !bytes.Contains(res.Data, []byte(">def</text>")) {
		t.Errorf("got %d diagrams and %.300s, want 3 and the earlier definition", res.Diagrams, res.Data)
	}
}

type recordingFS struct {
	fs.FS
	opens []string
}

func (f *recordingFS) Open(name string) (fs.File, error) {
	f.opens = append(f.opens, name)
	return f.FS.Open(name)
}

func TestRenderSkipsLaterIncludes(t *testing.T) {
	files := &recordingFS{FS: fstest.MapFS{"later.iuml": {Data: []byte("Carol -> Dave : later\n")}}}
	src := seqSource + "@startuml\n!include later.iuml\n@enduml\n"
	opts := &Options{FS: files}
	res, err := Render(t.Context(), src, opts)
	if err != nil || res.Diagrams != 2 || !bytes.Contains(res.Data, []byte(">hello</text>")) {
		t.Fatalf("expected the first diagram of two, got error %v", err)
	}
	// Rendering the selected diagram may look up plantuml.skin.
	if slices.Contains(files.opens, "later.iuml") {
		t.Errorf("rendering the first diagram opened the later include: %q", files.opens)
	}
	files.opens = nil
	blocks, err := Inspect(t.Context(), src, opts)
	if err != nil || len(blocks) != 2 || blocks[1].Err != nil || !slices.Contains(files.opens, "later.iuml") {
		t.Fatalf("Inspect: %d blocks, opened %q, error %v", len(blocks), files.opens, err)
	}
	for _, index := range []int{-1, 2} {
		files.opens = nil
		res, err := Render(t.Context(), src, &Options{FS: files, Diagram: index})
		if res != nil || !errors.Is(err, ErrNoDiagram) || len(files.opens) != 0 {
			t.Errorf("diagram %d: error %v, opened %q, want ErrNoDiagram without file access", index, err, files.opens)
		}
	}
}

func TestRenderMatchesInspectedBlock(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		page, line int
	}{
		{"second page", "A -> B : one\nnewpage\nB -> A : two", 1, 0},
		{"syntax error", "Alice -> Bob\nfoo bar baz", 0, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := seqSource + "@startuml\n" + tc.body + "\n@enduml\n" + seqSource
			opts := &Options{Diagram: 1, Page: tc.page}
			blocks, err := Inspect(t.Context(), src, opts)
			if err != nil || len(blocks) != 3 {
				t.Fatalf("Inspect: %d blocks, error %v", len(blocks), err)
			}
			var buf bytes.Buffer
			want, blockErr := blocks[1].Render(t.Context(), &buf, tc.page, opts)
			got, renderErr := Render(t.Context(), src, opts)
			for _, err := range []error{blockErr, renderErr} {
				if tc.line == 0 {
					if err != nil {
						t.Fatal(err)
					}
					continue
				}
				if se, ok := errors.AsType[*SyntaxError](err); !ok || se.Line != tc.line {
					t.Fatalf("error %v, want syntax error on line %d", err, tc.line)
				}
			}
			if got == nil || want == nil || got.Diagrams != len(blocks) || got.Pages != want.Pages ||
				got.Width != want.Width || got.Height != want.Height || got.Description != want.Description ||
				!bytes.Equal(got.Data, buf.Bytes()) {
				t.Error("selected page differs from the inspected block in output or metadata")
			}
		})
	}
}

type cancelWriter struct{ cancel context.CancelFunc }

func (w cancelWriter) Write(p []byte) (int, error) {
	w.cancel()
	return len(p), nil
}

func TestBlockCancelledDuringWrite(t *testing.T) {
	for _, src := range []string{seqSource, "@startuml\nAlice -> Bob\nfoo bar baz\n@enduml\n", "@startuml\n@enduml\n"} {
		blocks, err := Inspect(t.Context(), src, nil)
		if err != nil || len(blocks) != 1 {
			t.Fatalf("inspect: %d blocks, error %v", len(blocks), err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		res, err := blocks[0].Render(ctx, cancelWriter{cancel}, 0, nil)
		cancel()
		if !errors.Is(err, context.Canceled) || res != nil {
			t.Errorf("%q: result %v, error %v", src, res, err)
		}
	}
}

func TestRenderSyntaxErrorDetails(t *testing.T) {
	// Spec scenario "Syntax error details".
	src := "@startuml\nAlice -> Bob\nfoo bar baz\n@enduml\n"
	res, err := Render(context.Background(), src, nil)
	var se *SyntaxError
	if !errors.As(err, &se) || !errors.Is(err, ErrSyntax) {
		t.Fatalf("error %v, want a *SyntaxError", err)
	}
	if se.Line != 3 || se.Message != "Syntax Error? (Assumed diagram type: sequence)" {
		t.Errorf("syntax error %+v", se)
	}
	if res == nil || !bytes.HasPrefix(res.Data, []byte("<svg ")) || !bytes.Contains(res.Data, []byte("foo bar baz")) {
		t.Fatalf("no error image returned")
	}
	// The size upstream reports for this error image.
	if res.Width != 591 || res.Height != 340 {
		t.Errorf("error image %dx%d, want 591x340", res.Width, res.Height)
	}
	res, err = Render(context.Background(), src, &Options{NoErrorImage: true})
	if res != nil || !errors.As(err, &se) {
		t.Errorf("NoErrorImage: result %v, error %v", res, err)
	}
}

func TestIncludeErrorDetails(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		name, target, message string
		opts                  Options
		denied                bool
	}{
		{"denied URL", "https://example.invalid/style.iuml", "Cannot open URL", Options{SecurityProfile: "SANDBOX"}, true},
		{"denied file", "style.iuml", "cannot include style.iuml", Options{SecurityProfile: "SANDBOX", Dir: dir}, true},
		{"missing file", "style.iuml", "cannot include style.iuml", Options{Dir: dir}, false},
		{"missing host file", "style.iuml", "cannot include style.iuml", Options{SecurityProfile: "SANDBOX", FS: fstest.MapFS{}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "@startuml\n!include " + tc.target + "\nAlice -> Bob\n@enduml\n"
			blocks, err := Inspect(t.Context(), src, &tc.opts)
			if err != nil || len(blocks) != 1 {
				t.Fatalf("Inspect: %d blocks, error %v", len(blocks), err)
			}
			res, err := Render(t.Context(), src, &tc.opts)
			if res == nil || !bytes.Contains(res.Data, []byte(tc.message)) || bytes.Contains(res.Data, []byte(dir)) {
				t.Errorf("expected error image with %q and no resolved path", tc.message)
			}
			for _, got := range []error{blocks[0].Err, err} {
				se, ok := errors.AsType[*SyntaxError](got)
				if !ok || !errors.Is(got, ErrSyntax) || se.Line != 2 || se.Message != tc.message || got.Error() != se.Error() {
					t.Errorf("expected syntax diagnostic on line 2, got %v", got)
				}
				if errors.Is(got, ErrAccessDenied) != tc.denied {
					t.Errorf("error %v: want access denied %t", got, tc.denied)
				}
			}
		})
	}
}

func TestInspectBlocks(t *testing.T) {
	// Spec scenario "List blocks".
	src := "@startuml login\nAlice -> Bob : hi\n@enduml\n@startuml\nclass A\nclass B\nA --> B\n@enduml\n"
	blocks, err := Inspect(context.Background(), src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 2 {
		t.Fatalf("%d blocks", len(blocks))
	}
	if b := blocks[0]; b.Name != "login" || b.Type != "SEQUENCE" || b.Family != "uml" || b.Err != nil {
		t.Errorf("first block %+v", b)
	}
	if b := blocks[1]; b.Name != "" || b.Type != "CLASS" || b.Err != nil {
		t.Errorf("second block %+v", b)
	}
}

func TestRenderConcurrent(t *testing.T) {
	// Spec scenario "Concurrent renders": parallel renders with different
	// styling give the same output as each render alone. Themes are not
	// bundled yet (task 7.3), so the styling comes from config lines.
	type job struct {
		src  string
		opts *Options
	}
	var jobs []job
	for i, color := range []string{"red", "blue", "green", "orange"} {
		src := fmt.Sprintf("@startuml\nparticipant P%d\nP%d -> Q : msg %d\n@enduml\n", i, i, i)
		jobs = append(jobs, job{src, &Options{Config: []string{"skinparam participantBackgroundColor " + color}}})
	}
	want := make([][]byte, len(jobs))
	for i, j := range jobs {
		res, err := Render(context.Background(), j.src, j.opts)
		if err != nil {
			t.Fatal(err)
		}
		want[i] = res.Data
	}
	var wg sync.WaitGroup
	for round := range 8 {
		for i, j := range jobs {
			wg.Add(1)
			go func() {
				defer wg.Done()
				res, err := Render(context.Background(), j.src, j.opts)
				if err != nil {
					t.Error(err)
					return
				}
				if !bytes.Equal(res.Data, want[i]) {
					t.Errorf("round %d job %d: output differs from the render alone", round, i)
				}
			}()
		}
	}
	wg.Wait()
	if !strings.Contains(string(want[0]), `fill="#F00"`) {
		t.Errorf("the config line was not applied")
	}
}

// curatedCasesDir holds the curated conformance cases.
const curatedCasesDir = "testdata/conformance/cases"

// renderBenchmarkInput is one curated case, with the options that render it
// as the conformance suite does.
type renderBenchmarkInput struct {
	c    *conformance.Case
	opts *Options
}

// renderBenchmarkSets keeps every case in its original SVG benchmark and
// adds a separate PNG pass for cases that request it. A case with
// fixtures (<name>.files) renders in that directory, under the name of its
// file, as the CLI renders the copied case in tools/refgen.
func renderBenchmarkSets(tb testing.TB) map[string][]renderBenchmarkInput {
	tb.Helper()
	cases, err := conformance.LoadCases(os.DirFS(curatedCasesDir), ".")
	if err != nil {
		tb.Fatal(err)
	}
	sets := map[string][]renderBenchmarkInput{}
	for _, c := range cases {
		opts := &Options{}
		fixtures := filepath.Join(curatedCasesDir, filepath.FromSlash(c.ID)+".files")
		if fi, err := os.Stat(fixtures); err == nil && fi.IsDir() {
			opts.Dir = fixtures
			opts.Filename = path.Base(c.ID) + ".puml"
		}
		sets[c.Type] = append(sets[c.Type], renderBenchmarkInput{c, opts})
		if slices.Contains(c.Formats, "png") {
			png := *opts
			png.Format = PNG
			sets[c.Type+"/png"] = append(sets[c.Type+"/png"], renderBenchmarkInput{c, &png})
		}
	}
	return sets
}

// warmUp checks the expected outcome of the first diagram outside the
// measured loop. Some curated sources intentionally produce an error
// image or contain no diagram at all.
func (in renderBenchmarkInput) warmUp(tb testing.TB) {
	tb.Helper()
	data, err := os.ReadFile(filepath.Join("testdata/conformance/reference", in.c.ID, "meta.json"))
	if err != nil {
		tb.Fatal(err)
	}
	var ref conformance.Meta
	if err := json.Unmarshal(data, &ref); err != nil {
		tb.Fatalf("%s: %v", in.c.ID, err)
	}
	var want error
	switch {
	case len(ref.Blocks) == 0:
		want = ErrNoDiagram
	case ref.Blocks[0].Error != nil:
		want = ErrSyntax
	case in.c.Type == "unsupported":
		want = ErrUnsupportedDiagram
	}
	res, err := Render(tb.Context(), in.c.Source, in.opts)
	if !errors.Is(err, want) {
		tb.Fatalf("%s: got %v, want %v", in.c.ID, err, want)
	}
	if want == ErrNoDiagram {
		return
	}
	if res == nil || len(res.Data) == 0 {
		tb.Fatalf("%s: no %s output", in.c.ID, in.opts.Format)
	}
	if in.opts.Format == PNG && !bytes.HasPrefix(res.Data, []byte("\x89PNG\r\n\x1a\n")) {
		tb.Fatalf("%s: missing PNG signature", in.c.ID)
	}
}

// BenchmarkRender measures a complete pass over one type and format.
// The benchmark job compares it with the base of each PR (tools/benchcmp).
func BenchmarkRender(b *testing.B) {
	sets := renderBenchmarkSets(b)
	for _, name := range slices.Sorted(maps.Keys(sets)) {
		b.Run(name, func(b *testing.B) {
			set := sets[name]
			// The first pass does the one-time setup of the process (command
			// lists, standard library, fonts). The first call of b.Loop
			// resets the timer and the allocation counters, so this pass is
			// not measured, and B/op does not depend on how many passes the
			// machine runs in the benchmark time.
			for _, in := range set {
				in.warmUp(b)
			}
			b.ReportAllocs()
			for b.Loop() {
				for _, in := range set {
					Render(b.Context(), in.c.Source, in.opts)
				}
			}
		})
	}
}

// BenchmarkRenderSmallPNG renders a small sequence diagram to PNG, to measure
// the allocations of PNG output locally. CI runs the curated sets instead.
func BenchmarkRenderSmallPNG(b *testing.B) {
	opts := &Options{Format: PNG}
	// Not measured, as the first pass of BenchmarkRender
	Render(b.Context(), seqSource, opts)
	b.ReportAllocs()
	for b.Loop() {
		Render(b.Context(), seqSource, opts)
	}
}

// BenchmarkRenderSelectDiagram measures the cost of preceding and following
// blocks separately, drawing the same SVG in each case.
func BenchmarkRenderSelectDiagram(b *testing.B) {
	for _, n := range []int{1, 10, 100, 1000} {
		src := strings.Repeat(seqSource, n)
		for _, sel := range []struct {
			name  string
			index int
		}{{"first", 0}, {"last", n - 1}} {
			b.Run(fmt.Sprintf("%s/%d", sel.name, n), func(b *testing.B) {
				opts := &Options{Diagram: sel.index}
				if _, err := Render(b.Context(), src, opts); err != nil {
					b.Fatal(err)
				}
				b.ReportAllocs()
				for b.Loop() {
					if _, err := Render(b.Context(), src, opts); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

func TestRenderBenchmarkTypes(t *testing.T) {
	// Spec scenario "One result per diagram type". Every case goes into
	// the SVG pass, even when it has no SVG reference.
	cases, err := conformance.LoadCases(os.DirFS(curatedCasesDir), ".")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]*conformance.Case{}
	for _, c := range cases {
		want[c.Type] = append(want[c.Type], c)
		if slices.Contains(c.Formats, "png") {
			want[c.Type+"/png"] = append(want[c.Type+"/png"], c)
		}
	}
	for _, typ := range []string{"sequence", "sequence/png", "class", "timing", "unsupported", "welcome"} {
		if len(want[typ]) == 0 {
			t.Errorf("no curated case of type %s", typ)
		}
	}
	sets := renderBenchmarkSets(t)
	if len(sets) != len(want) {
		t.Errorf("%d sets, want %d: %v", len(sets), len(want), slices.Sorted(maps.Keys(sets)))
	}
	for name, cases := range want {
		set := sets[name]
		if len(set) != len(cases) {
			t.Errorf("%s: %d sources, want %d", name, len(set), len(cases))
			continue
		}
		format := SVG
		if strings.HasSuffix(name, "/png") {
			format = PNG
		}
		for i, c := range cases {
			in := set[i]
			if in.c.ID != c.ID || in.opts.Format != format {
				t.Errorf("%s[%d]: want %s as %s", name, i, c.ID, format)
			}
			if c.ID == "sprites/color-sprite" {
				dir := filepath.Join(curatedCasesDir, "sprites", "color-sprite.files")
				if in.opts.Dir != dir || in.opts.Filename != "color-sprite.puml" {
					t.Errorf("%s: lost fixture directory or file name for %s", name, c.ID)
				}
			}
			in.warmUp(t)
		}
	}
}

func TestRenderAfterOtherRenders(t *testing.T) {
	// A render does not depend on the renders that ran before it in the
	// process: what renders share (the deflate writers, the normalized
	// skinparam keys, the checked leaf patterns) carries nothing of one
	// render into another. The C4 library sets many skinparams.
	c4 := "@startuml\n!include <C4/C4_Container>\nPerson(user, \"User\")\nContainer(api, \"API\", \"Go\")\nRel(user, api, \"Uses\")\n@enduml\n"
	render := func(src string) []byte {
		t.Helper()
		res, err := Render(t.Context(), src, nil)
		if err != nil {
			t.Fatal(err)
		}
		return res.Data
	}
	first := render(seqSource)
	c4First, c4Again := render(c4), render(c4)
	again := render(seqSource)
	if !bytes.Contains(first, []byte("<?plantuml-src ")) {
		t.Fatalf("no encoded source in %.200s", first)
	}
	if !bytes.Equal(first, again) {
		t.Errorf("the sequence diagram differs after the C4 renders:\n%s\n%s", first, again)
	}
	if !bytes.Equal(c4First, c4Again) {
		t.Errorf("the second C4 render differs from the first")
	}
}
