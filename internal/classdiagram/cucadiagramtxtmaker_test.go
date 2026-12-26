// SPDX-License-Identifier: MIT
// Provenance: original

package classdiagram

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/ekalinin/gogv"
	"github.com/ekalinin/gopuml/internal/dot"
	"github.com/ekalinin/gopuml/internal/export"
	"github.com/ekalinin/gopuml/internal/klimt/font"
	"github.com/ekalinin/gopuml/internal/svek"
)

func TestClassTXTMembers(t *testing.T) {
	// PlantUML MIT 1.2026.9 -ttxt -pipe, including trailing spaces.
	// One entity needs no layout even with a missing named dot.
	layout := svek.Layout{Config: dot.Config{DotPath: "/nonexistent/graphviz/dot"}}
	for _, tc := range []struct{ src, want string }{
		{"hide members\nclass A {\n value\n method()\n}",
			",-.\n|A|\n| |\n`-'\n"},
		{"hide fields\nclass A {\n value\n method()\n}",
			",--------.\n|A       |\n|--------|\n|value   |\n|method()|\n`--------'\n"},
		{"class \"Long\\nName\" as C {\nfirst\\nsecond\n}",
			",------.\n|Long  |\n|------|\n|first |\n|second|\n|      |\n`------'\n"},
		{"class \"用户\" as C {\n+名前()\n}",
			",-------.\n|用户   |\n|-------|\n|+名前()|\n`-------'\n"},
	} {
		d := parseClass(t, "@startuml\n"+tc.src+"\n@enduml")
		var buf bytes.Buffer
		data, err := d.ExportDiagramLayout(t.Context(), &buf, 0, export.NewFileFormatOption(font.FormatATXT), layout)
		if err != nil || data == nil || buf.String() != tc.want {
			t.Errorf("%s: error %v, data %v, got %q, want %q", tc.src, err, data, buf.String(), tc.want)
		}
	}
}

func TestClassTXTDirectionHint(t *testing.T) {
	// The pinned Graphviz 14.0.1 puts B on the left. Other versions
	// may order a rank differently, so exercise the built-in engine.
	d := parseClass(t, "@startuml\nA -left-> B\n@enduml")
	var buf bytes.Buffer
	_, err := d.ExportDiagramLayout(t.Context(), &buf, 0, export.NewFileFormatOption(font.FormatATXT),
		svek.Layout{Engine: &dot.Gogv{}})
	if err != nil {
		t.Fatal(err)
	}
	if want := ",-.  ,-.\n|B|  |A|\n|-|--|-|\n`-'  `-'\n"; buf.String() != want {
		t.Errorf("got %q, want %q", buf.String(), want)
	}
}

func TestClassTXTInvisiblePath(t *testing.T) {
	d := parseClass(t, "@startuml\nclass A\nA -> B\n@enduml")
	d.Links()[0].SetInvis(true)
	var buf bytes.Buffer
	_, err := d.ExportDiagramLayout(t.Context(), &buf, 0, export.NewFileFormatOption(font.FormatATXT),
		svek.Layout{Engine: &dot.Gogv{}})
	if err != nil {
		t.Fatal(err)
	}
	// The edge forces the same rank but draws no line.
	if want := ",-.  ,-.\n|A|  |B|\n|-|  |-|\n`-'  `-'\n"; buf.String() != want {
		t.Errorf("got %q, want %q", buf.String(), want)
	}
}

func TestClassTXTLayoutErrors(t *testing.T) {
	d := parseClass(t, "@startuml\nclass Order\nOrder --> Customer\n@enduml")
	opt := export.NewFileFormatOption(font.FormatATXT)
	var buf bytes.Buffer
	missing := svek.Layout{Config: dot.Config{DotPath: "/nonexistent/graphviz/dot"}}
	data, err := d.ExportDiagramLayout(t.Context(), &buf, 0, opt, missing)
	if !errors.Is(err, dot.ErrNotFound) || data != nil || buf.Len() != 0 {
		t.Fatalf("missing dot: error %v, data %v, output %q", err, data, buf.String())
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	engine := &dot.Gogv{Render: func(inner context.Context, _, _ string) ([]byte, []gogv.Warning, error) {
		cancel()
		if inner.Err() == nil {
			t.Error("cancellation did not reach the layout engine")
		}
		return nil, nil, inner.Err()
	}}
	data, err = d.ExportDiagramLayout(ctx, &buf, 0, opt, svek.Layout{Engine: engine})
	if !errors.Is(err, context.Canceled) || data != nil || buf.Len() != 0 {
		t.Fatalf("cancelled: error %v, data %v, output %q", err, data, buf.String())
	}
}

func TestClassTXTUnsupportedBody(t *testing.T) {
	d := parseClass(t, "@startuml\nclass Text\njson Data {\"a\":1}\nText --> Data\n@enduml")
	var buf bytes.Buffer
	data, err := d.ExportDiagram(&buf, 0, export.NewFileFormatOption(font.FormatATXT))
	if !errors.Is(err, export.ErrNotImplemented) || data != nil || buf.Len() != 0 {
		t.Errorf("JSON body: error %v, data %v, output %q", err, data, buf.String())
	}
}

func TestClassTXTWriterError(t *testing.T) {
	d := parseClass(t, "@startuml\nclass A\n@enduml")
	r, w := io.Pipe()
	r.Close()
	defer w.Close()
	data, err := d.ExportDiagram(w, 0, export.NewFileFormatOption(font.FormatATXT))
	if !errors.Is(err, io.ErrClosedPipe) || data != nil {
		t.Errorf("closed pipe: error %v, data %v", err, data)
	}
}
