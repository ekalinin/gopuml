// SPDX-License-Identifier: MIT
// Provenance: original

package svek_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ekalinin/gogv"
	"github.com/ekalinin/gopuml/internal/classdiagram"
	"github.com/ekalinin/gopuml/internal/core"
	"github.com/ekalinin/gopuml/internal/dot"
	"github.com/ekalinin/gopuml/internal/engine"
	"github.com/ekalinin/gopuml/internal/export"
	"github.com/ekalinin/gopuml/internal/klimt/font"
	"github.com/ekalinin/gopuml/internal/svek"
)

var sourceLines = regexp.MustCompile(` (data-source-line|codeLine)="\d+"`)

const twoClasses = "@startuml\nclass A\nclass B\nA --> B\n@enduml\n"

func parseSource(t *testing.T, src string) *classdiagram.ClassDiagram {
	t.Helper()
	blocks, err := engine.Parse(context.Background(), core.NewRenderContext(), engine.Source{Text: src})
	if err != nil {
		t.Fatal(err)
	}
	d, ok := blocks[0].Diagram.(*classdiagram.ClassDiagram)
	if !ok {
		t.Fatalf("not a class diagram: %T", blocks[0].Diagram)
	}
	return d
}

func export1(ctx context.Context, d *classdiagram.ClassDiagram, layout svek.Layout) (string, export.ImageData, error) {
	var buf bytes.Buffer
	data, err := d.ExportDiagramLayout(ctx, &buf, 0, export.NewFileFormatOptionMetadata(font.FormatSVG, false), layout)
	return buf.String(), data, err
}

// countingEngine counts the layouts of the engine it wraps.
type countingEngine struct {
	inner dot.Engine
	calls int
}

func (c *countingEngine) Layout(ctx context.Context, dotString string) ([]byte, error) {
	c.calls++
	return c.inner.Layout(ctx, dotString)
}

// noDotNamed is a host whose environment names no dot.
var noDotNamed = dot.Host{Getenv: func(string) string { return "" }}

func TestClassDiagramWithoutDot(t *testing.T) {
	// Spec graph-layout "Class diagram without Graphviz": without a named
	// dot, the built-in engine lays the diagram out.
	svg, data, err := export1(context.Background(), parseSource(t, twoClasses),
		svek.Layout{Config: dot.Config{Host: noDotNamed}})
	if err != nil || data == nil {
		t.Fatalf("error %v, image %v", err, data != nil)
	}
	for _, want := range []string{">A</text>", ">B</text>", "<!--link A to B-->"} {
		if !strings.Contains(svg, want) {
			t.Errorf("the drawing has no %s", want)
		}
	}
}

func TestNamedDotMissingReportsError(t *testing.T) {
	// Spec graph-layout "Named dot is missing": an error stating that dot
	// was not found, with an error image.
	d := parseSource(t, twoClasses)
	layout := svek.Layout{Config: dot.Config{DotPath: "/nonexistent/graphviz/dot"}}
	svg, data, err := export1(context.Background(), d, layout)
	if !errors.Is(err, dot.ErrNotFound) {
		t.Fatalf("error %v, want dot.ErrNotFound", err)
	}
	if data == nil || svg == "" {
		t.Fatal("no error image")
	}
	for _, want := range []string{"Dot Executable: /nonexistent/graphviz/dot", "Dot executable does not exist",
		"Cannot find Graphviz. You should try"} {
		if !strings.Contains(svg, want) {
			t.Errorf("the image does not say %q", want)
		}
	}
}

func TestSmetanaPragmaUsesEngineOfRender(t *testing.T) {
	// Spec graph-layout "Smetana pragma before the port", preprocessor
	// "Layout pragma for an unsupported engine" (elk) and design D16:
	// smetana, elk and vizjs are laid out with the engine of the render,
	// the built-in engine when no dot is named.
	eng, err := dot.Config{Host: noDotNamed}.NewEngine()
	if _, ok := eng.(*dot.Gogv); err != nil || !ok {
		t.Fatalf("engine %#v, error %v; want the built-in engine", eng, err)
	}
	layout := svek.Layout{Engine: eng}
	want, _, err := export1(context.Background(), parseSource(t, twoClasses), layout)
	if err != nil {
		t.Fatal(err)
	}
	for _, engineName := range []string{"smetana", "elk", "vizjs"} {
		src := strings.Replace(twoClasses, "@startuml\n", "@startuml\n!pragma layout "+engineName+"\n", 1)
		counting := &countingEngine{inner: layout.Engine}
		got, _, err := export1(context.Background(), parseSource(t, src), svek.Layout{Engine: counting})
		if err != nil {
			t.Fatalf("%s: %v", engineName, err)
		}
		if counting.calls != 1 {
			t.Errorf("%s: the engine ran %d times", engineName, counting.calls)
		}
		if engineName == "smetana" {
			// PlantUML MIT 1.2026.9, testdata/golden/smetana.svg.
			for _, attr := range []string{`viewBox="0 0 64 160"`, `x="6" y="12"`, `x="6" y="96"`} {
				if !strings.Contains(got, attr) {
					t.Errorf("missing Smetana geometry %s", attr)
				}
			}
			continue
		}
		// The pragma line moves the source lines of the elements.
		if sourceLines.ReplaceAllString(got, "") != sourceLines.ReplaceAllString(want, "") {
			t.Errorf("%s: the drawing differs from the layout without the pragma", engineName)
		}
	}
}

func TestSmetanaRolesBetweenClasses(t *testing.T) {
	// A single dash keeps the classes on the same rank. After rotation
	// both roles and both multiplicities fit in the gap from y=60 to y=78.
	src := `@startuml
!pragma layout smetana
left to right direction
class A
class B
A "1"/"owner" -> "*"/"items" B
@enduml
`
	svg, _, err := export1(t.Context(), parseSource(t, src), svek.Layout{Config: dot.Config{Host: noDotNamed}})
	if err != nil {
		t.Fatal(err)
	}
	inGap := regexp.MustCompile(`<text[^>]* y="7[0-7](\.[0-9]+)?"[^>]*>(1|\*|owner|items)</text>`)
	if got := inGap.FindAllString(svg, -1); len(got) != 4 {
		t.Errorf("want all four end labels between the classes, got %v", got)
	}
}

func TestSmetanaGroupFallback(t *testing.T) {
	for _, link := range []string{"A --> B", `A /"-tailOnly" --> B`} {
		render := func(pragma string) string {
			t.Helper()
			src := "@startuml\n" + pragma + "package P {\nclass A\nclass B\n" + link + "\n}\n@enduml\n"
			svg, _, err := export1(t.Context(), parseSource(t, src), svek.Layout{})
			if err != nil {
				t.Fatal(err)
			}
			return sourceLines.ReplaceAllString(svg, "")
		}
		if render("!pragma layout smetana\n") != render("") {
			t.Errorf("unexpected layout change for %s", link)
		}
	}
}

func TestGogvFailureOnFirstClassDiagramKeepsSecond(t *testing.T) {
	// Spec graph-layout "Built-in engine fails on one diagram": the first
	// diagram reports the engine's message, the second still renders.
	calls := 0
	layout := svek.Layout{Engine: &dot.Gogv{Render: func(ctx context.Context, src, format string) ([]byte, []gogv.Warning, error) {
		if calls++; calls == 1 {
			panic("first layout")
		}
		return gogv.Render(ctx, src, format)
	}}}
	svg, data, err := export1(context.Background(), parseSource(t, twoClasses), layout)
	if !errors.Is(err, dot.ErrFailed) || !strings.Contains(err.Error(), "panic: first layout") {
		t.Fatalf("first diagram: error %v, want dot.ErrFailed with the engine's message", err)
	}
	if data == nil || !strings.Contains(svg, "panic: first layout") {
		t.Errorf("first diagram: the image does not show the engine's message")
	}
	svg, _, err = export1(context.Background(), parseSource(t, "@startuml\nclass C\nclass D\nC --> D\n@enduml\n"), layout)
	if err != nil || !strings.Contains(svg, ">C</text>") || !strings.Contains(svg, ">D</text>") {
		t.Fatalf("second diagram: error %v", err)
	}
}

// fakeEngine returns a fixed result.
type fakeEngine struct {
	svg []byte
	err error
}

func (f fakeEngine) Layout(context.Context, string) ([]byte, error) { return f.svg, f.err }

func TestLayoutFailureImage(t *testing.T) {
	// Spec graph-layout "dot failure" and "dot timeout": the error comes
	// with an image that shows dot's message (design D16).
	for _, tc := range []struct {
		err     error
		is      error
		message string
	}{
		{&dot.FailureError{Path: "/usr/bin/dot", ExitCode: 1, Stderr: "Error: syntax error in line 1"}, dot.ErrFailed,
			"syntax error in line 1"},
		{&dot.TimeoutError{Path: "/usr/bin/dot", Timeout: time.Second}, dot.ErrTimeout, "timed out after 1s"},
	} {
		svg, data, err := export1(context.Background(), parseSource(t, twoClasses),
			svek.Layout{Engine: fakeEngine{err: tc.err}})
		if !errors.Is(err, tc.is) {
			t.Errorf("error %v, want %v", err, tc.is)
		}
		if data == nil || !strings.Contains(svg, tc.message) {
			t.Errorf("the image does not show %q", tc.message)
		}
	}
	// Output that is not dot's SVG is reported as a failure too.
	_, data, err := export1(context.Background(), parseSource(t, twoClasses), svek.Layout{Engine: fakeEngine{}})
	if !errors.Is(err, dot.ErrFailed) || data == nil {
		t.Errorf("empty output: error %v, image %v", err, data != nil)
	}
}

// blockingEngine waits for the context to be done.
type blockingEngine struct{ started chan struct{} }

func (b blockingEngine) Layout(ctx context.Context, _ string) ([]byte, error) {
	close(b.started)
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestCancelledLayoutWritesNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	eng := blockingEngine{started: make(chan struct{})}
	go func() {
		<-eng.started
		cancel()
	}()
	var buf bytes.Buffer
	d := parseSource(t, twoClasses)
	data, err := d.ExportDiagramLayout(ctx, &buf, 0, export.NewFileFormatOption(font.FormatSVG),
		svek.Layout{Engine: eng})
	if !errors.Is(err, context.Canceled) || data != nil || buf.Len() != 0 {
		t.Errorf("error %v, data %v, %d bytes written", err, data, buf.Len())
	}
}

func TestDegeneratedDiagramDoesNotNeedDot(t *testing.T) {
	// Upstream draws a diagram of a single entity without Graphviz.
	d := parseSource(t, "@startuml\nclass A\n@enduml\n")
	counting := &countingEngine{inner: fakeEngine{err: errors.New("must not run")}}
	svg, _, err := export1(context.Background(), d, svek.Layout{Engine: counting})
	if err != nil || counting.calls != 0 || !strings.Contains(svg, ">A</text>") {
		t.Errorf("error %v, %d layouts", err, counting.calls)
	}
}

func TestDotStringSkek(t *testing.T) {
	d := parseSource(t, "@startuml\n!pragma aspect 0,5\n!pragma ratio fill\nclass A\n@enduml\n")
	got := svek.DotStringSkek(d.Cuca(), d.DotStrings())
	want := []string{"nodesep=.35;", "ranksep=0.8;", "aspect=0.5;", "ratio=fill;"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestConcurrentLayouts(t *testing.T) {
	// Each render has its own layout state (design D3): concurrent renders
	// of the same source give the same drawing.
	dotSvg, err := os.ReadFile("testdata/golden/bigdiagram.dot14.svg")
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile("testdata/cases/bigdiagram.puml")
	if err != nil {
		t.Fatal(err)
	}
	want, _, err := export1(context.Background(), parseSource(t, string(src)), svek.Layout{Engine: fakeEngine{svg: dotSvg}})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan string, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d := parseSource(t, string(src))
			got, _, err := export1(context.Background(), d, svek.Layout{Engine: fakeEngine{svg: dotSvg}})
			if err != nil || got != want {
				errs <- fmt.Sprint("concurrent render differs: ", err)
			}
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
}

// renderingEngine is an engine that records what it is asked to write.
type renderingEngine struct {
	fakeEngine
	src, format string
}

func (r *renderingEngine) RenderFormat(_ context.Context, src, format string) ([]byte, error) {
	r.src, r.format = src, format
	return []byte("output"), nil
}

func TestLayoutRenderFormat(t *testing.T) {
	const src = "digraph G {\na -> b\n}\n"
	eng := &renderingEngine{}
	out, err := svek.Layout{Engine: eng}.RenderFormat(t.Context(), src, "png")
	if err != nil || string(out) != "output" || eng.src != src || eng.format != "png" {
		t.Errorf("injected engine: output %q, error %v, asked for %q in %q", out, err, eng.src, eng.format)
	}

	_, err = svek.Layout{Config: dot.Config{DotPath: "/missing/dot"}}.RenderFormat(t.Context(), src, "svg")
	if _, ok := errors.AsType[*dot.NotFoundError](err); !ok {
		t.Errorf("missing dot: error %v, want a *dot.NotFoundError", err)
	}

	out, err = svek.Layout{Config: dot.Config{Host: noDotNamed}}.RenderFormat(t.Context(), src, "svg")
	if err != nil || !strings.Contains(string(out), "(gogv)") {
		t.Errorf("no named dot: output %.100q, error %v, want the SVG of gogv", out, err)
	}
}
