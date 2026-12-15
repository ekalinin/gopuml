// SPDX-License-Identifier: MIT
// Provenance: original

package dot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image/png"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/ekalinin/gogv"
)

func TestGogvLayout(t *testing.T) {
	svg, err := (&Gogv{}).Layout(context.Background(), testDotSource)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<svg", `class="node"`} {
		if !strings.Contains(string(svg), want) {
			t.Errorf("the SVG of %q has no %s", testDotSource, want)
		}
	}
}

func TestGogvFailures(t *testing.T) {
	for _, tc := range []struct {
		name   string
		render func(context.Context, string, string) ([]byte, []gogv.Warning, error)
		want   string
	}{
		{"panic", func(context.Context, string, string) ([]byte, []gogv.Warning, error) { panic("boom") }, "panic: boom"},
		{"error", func(context.Context, string, string) ([]byte, []gogv.Warning, error) {
			return nil, nil, errors.New("syntax error in line 1")
		}, "syntax error in line 1"},
		{"not SVG", func(context.Context, string, string) ([]byte, []gogv.Warning, error) {
			return []byte("graph 1 1 1\n"), nil, nil
		}, "output is not SVG"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := (&Gogv{Render: tc.render}).Layout(context.Background(), testDotSource)
			var fe *FailureError
			if !errors.As(err, &fe) || !errors.Is(err, ErrFailed) || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v, want a *FailureError with %q", err, tc.want)
			}
		})
	}
}

// waitForContext is a gogv that does not finish before its context is done.
func waitForContext(ctx context.Context, _, _ string) ([]byte, []gogv.Warning, error) {
	<-ctx.Done()
	return nil, nil, ctx.Err()
}

func TestGogvTimeout(t *testing.T) {
	// Spec graph-layout "Built-in layout timeout": with a timeout of 1
	// second, the layout is stopped and reports a timeout.
	start := time.Now()
	_, err := (&Gogv{Timeout: time.Second, Render: waitForContext}).Layout(context.Background(), testDotSource)
	elapsed := time.Since(start)
	var te *TimeoutError
	if !errors.As(err, &te) || !errors.Is(err, ErrTimeout) || te.Timeout != time.Second {
		t.Fatalf("error %v, want a *TimeoutError of 1s", err)
	}
	if elapsed < time.Second || elapsed > 5*time.Second {
		t.Errorf("the layout stopped after %s, want about 1s", elapsed)
	}
}

func TestGogvCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(10*time.Millisecond, cancel)
	_, err := (&Gogv{Render: waitForContext}).Layout(ctx, testDotSource)
	if !errors.Is(err, context.Canceled) || errors.Is(err, ErrTimeout) {
		t.Errorf("error %v, want context.Canceled and no timeout", err)
	}
}

func TestGogvVersion(t *testing.T) {
	line := gogvVersionLine()
	// The test binary names the gogv of go.mod, without its leading "v".
	if !regexp.MustCompile(`^dot - graphviz version 16\.1\.0 \(gogv [^v ][^ ]*\)$`).MatchString(line) {
		t.Errorf("version line %q", line)
	}
	if v := (&Gogv{}).GraphvizVersion(context.Background()); v != numberedGraphvizVersion(1601) {
		t.Errorf("Graphviz version %v, want 1601", v)
	}
}

func TestGogvRenderFormat(t *testing.T) {
	g := &Gogv{}
	for _, tc := range []struct {
		name, src, format string
		check             func(out string) bool
		want              string
	}{
		{"svg", "digraph G {\na -> b\n}\n", "svg",
			func(out string) bool { return strings.HasPrefix(out, "<?xml") && strings.Contains(out, "(gogv)") },
			"the SVG document of gogv"},
		{"Graphviz warning", "digraph G {\na -> 1b\n}\n", "svg",
			func(out string) bool {
				return strings.HasPrefix(out, "Warning: syntax ambiguity - badly delimited number '1b' in line 2 of <stdin> splits into two tokens\n<?xml")
			},
			"the warning line, then the SVG document"},
		{"not supported yet", "digraph G {\na [shape=record]\n}\n", "svg",
			func(out string) bool { return strings.HasPrefix(out, "<?xml") && !strings.Contains(out, "Warning") },
			"the SVG document without a warning"},
		{"syntax error", "digraph G {\na ->\n}\n", "svg",
			func(out string) bool { return out == "Error: <stdin>: syntax error in line 3 near '}'\n" },
			"the error line of dot"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := g.RenderFormat(t.Context(), tc.src, tc.format)
			if err != nil {
				t.Fatal(err)
			}
			if !tc.check(string(out)) {
				t.Errorf("output %.200q, want %s", out, tc.want)
			}
		})
	}
}

func TestGogvRenderPNG(t *testing.T) {
	g := &Gogv{}
	// The warning for 1b must not precede the PNG signature.
	out, err := g.RenderFormat(t.Context(), "digraph G {\na -> 1b\n}\n", "png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(out)); err != nil {
		t.Fatal(err)
	}
	// A parse error after a complete graph must discard its partial output.
	out, err = g.RenderFormat(t.Context(), "digraph G { a -> b }\ndigraph H { a -> }", "png")
	if !errors.Is(err, ErrFailed) || len(out) != 0 {
		t.Errorf("got %d bytes, error %v, want only a layout failure", len(out), err)
	}
}

func TestGogvRenderFormatFailures(t *testing.T) {
	_, err := (&Gogv{}).RenderFormat(t.Context(), testDotSource, "unknown")
	if fe, ok := errors.AsType[*FailureError](err); !ok || !strings.Contains(fe.Error(), `Format: "unknown" not recognized`) {
		t.Errorf("unknown format: error %v, want a *FailureError for the format", err)
	}
	_, err = (&Gogv{Render: func(context.Context, string, string) ([]byte, []gogv.Warning, error) { panic("boom") }}).RenderFormat(t.Context(), testDotSource, "svg")
	if fe, ok := errors.AsType[*FailureError](err); !ok || !strings.Contains(fe.Error(), "panic: boom") {
		t.Errorf("panic: error %v, want a *FailureError", err)
	}
	_, err = (&Gogv{Timeout: 100 * time.Millisecond, Render: waitForContext}).RenderFormat(t.Context(), testDotSource, "svg")
	if _, ok := errors.AsType[*TimeoutError](err); !ok {
		t.Errorf("slow layout: error %v, want a *TimeoutError", err)
	}
}

func TestGogvOutput(t *testing.T) {
	out, err := (&Gogv{}).Output(t.Context(), "digraph g { a -> b }", "json0")
	if err != nil {
		t.Fatal(err)
	}
	var layout struct {
		Objects []struct {
			Name string `json:"name"`
		} `json:"objects"`
		Edges []struct {
			Pos string `json:"pos"`
		} `json:"edges"`
	}
	if err := json.Unmarshal(out, &layout); err != nil {
		t.Fatalf("json0 output %.200q: %v", out, err)
	}
	if len(layout.Objects) != 2 || layout.Objects[0].Name != "a" || layout.Objects[1].Name != "b" {
		t.Errorf("objects %+v, want a and b", layout.Objects)
	}
	if len(layout.Edges) != 1 || !strings.HasPrefix(layout.Edges[0].Pos, "e,") {
		t.Errorf("edges %+v, want one edge whose pos starts with e,", layout.Edges)
	}
}

func TestGogvOutputDropsWarnings(t *testing.T) {
	g := &Gogv{Render: func(context.Context, string, string) ([]byte, []gogv.Warning, error) {
		out, warnings, err := gogv.Render(context.Background(), "digraph G {\na -> 1b\n}\n", "json0")
		if len(warnings) == 0 {
			t.Fatal("the fake has no warning to drop")
		}
		return out, warnings, err
	}}
	out, err := g.Output(t.Context(), "", "json0")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(out), "{") || strings.Contains(string(out), "Warning") {
		t.Errorf("output %.200q, want the JSON document without the warning", out)
	}
}

func TestGogvOutputFailures(t *testing.T) {
	_, err := (&Gogv{Render: func(context.Context, string, string) ([]byte, []gogv.Warning, error) { panic("boom") }}).Output(t.Context(), testDotSource, "json0")
	if fe, ok := errors.AsType[*FailureError](err); !ok || !strings.Contains(fe.Error(), "panic: boom") {
		t.Errorf("panic: error %v, want a *FailureError", err)
	}
	_, err = (&Gogv{Timeout: 50 * time.Millisecond, Render: waitForContext}).Output(t.Context(), testDotSource, "json0")
	if _, ok := errors.AsType[*TimeoutError](err); !ok {
		t.Errorf("slow layout: error %v, want a *TimeoutError", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = (&Gogv{Render: waitForContext}).Output(ctx, testDotSource, "json0")
	if !errors.Is(err, context.Canceled) || errors.Is(err, ErrTimeout) {
		t.Errorf("canceled context: error %v, want context.Canceled and no timeout", err)
	}
}
