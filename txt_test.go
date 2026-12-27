// SPDX-License-Identifier: MIT
// Provenance: original

package gopuml

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestRenderSequenceAsTXT(t *testing.T) {
	// Spec scenario "ASCII sequence diagram"; the texts are the reference
	// jar's.
	for format, want := range map[Format]string{
		TXT: ",-----.   ,---.\n|Alice|   |Bob|\n`--+--'   `-+-'\n   | hello  |\n   |------->|\n   |        |\n" +
			",--+--.   ,-+-.\n|Alice|   |Bob|\n`-----'   `---'\n",
		UTXT: "┌─────┐   ┌───┐\n│Alice│   │Bob│\n└──┬──┘   └─┬─┘\n   │ hello  │\n   │───────>│\n   │        │\n" +
			"┌──┴──┐   ┌─┴─┐\n│Alice│   │Bob│\n└─────┘   └───┘\n",
	} {
		res, err := Render(context.Background(), seqSource, &Options{Format: format})
		if err != nil {
			t.Fatalf("%v: %v", format, err)
		}
		if string(res.Data) != want {
			t.Errorf("%v: got\n%s\nwant\n%s", format, res.Data, want)
		}
		if res.Description != "(2 participants)" || res.Width != 0 || res.Height != 0 {
			t.Errorf("%v: metadata %+v", format, res)
		}
	}
}

func TestRenderClassAndActivityTXT(t *testing.T) {
	for _, tc := range []struct {
		name, src     string
		width, height int
	}{
		{"class-detected", "@startuml\nclass Order\nOrder --> Customer\n@enduml\n", 0, 0},
		{"activity-detected", "@startuml\nstart\n:Read input;\nstop\n@enduml\n", 65, 146},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want, err := os.ReadFile("testdata/conformance/reference/diagram-source/" + tc.name + "/block0-page0.atxt")
			if err != nil {
				t.Fatal(err)
			}
			res, err := Render(t.Context(), tc.src, &Options{Format: TXT})
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(res.Data, want) || res.Width != tc.width || res.Height != tc.height {
				t.Errorf("TXT (%d x %d) = %q, want (%d x %d) %q", res.Width, res.Height, res.Data, tc.width, tc.height, want)
			}
			if res, err := Render(t.Context(), tc.src, &Options{Format: UTXT}); res != nil || !errors.Is(err, ErrUnsupportedFormat) {
				t.Errorf("UTXT = (%v, %v), want nil, ErrUnsupportedFormat", res, err)
			}
		})
	}
}

func TestActivitySwimlanesAcrossFormats(t *testing.T) {
	const src = "@startuml\n|A|\nstart\n:Test a longer action;\n|B|\n:Write;\nstop\n@enduml\n"
	blocks, err := Inspect(t.Context(), src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, format := range []Format{SVG, TXT, PNG, TXT, SVG} {
		opt := &Options{Format: format}
		want, err := Render(t.Context(), src, opt)
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		got, err := blocks[0].Render(t.Context(), &out, 0, opt)
		if err != nil {
			t.Fatal(err)
		}
		if got.Width != want.Width || got.Height != want.Height || !bytes.Equal(out.Bytes(), want.Data) {
			t.Errorf("%s: reused block %dx%d (%d bytes), fresh %dx%d (%d bytes)",
				format, got.Width, got.Height, out.Len(), want.Width, want.Height, len(want.Data))
		}
	}
}

func TestRenderTimingDiagramAsTXTIsUnsupported(t *testing.T) {
	// Spec scenario "TXT timing diagram": upstream draws it with its generic
	// text output, this release reports that the format is not supported for
	// the type.
	src := "@startuml\nconcise \"Web User\" as WU\n@0\nWU is Idle\n@enduml\n"
	for _, format := range []Format{TXT, UTXT} {
		res, err := Render(context.Background(), src, &Options{Format: format})
		if !errors.Is(err, ErrUnsupportedFormat) {
			t.Fatalf("%v: err = %v, want ErrUnsupportedFormat", format, err)
		}
		if msg := err.Error(); !strings.Contains(msg, "TXT output is not supported for timing diagrams") {
			t.Errorf("%v: message %q does not name the format and the diagram type", format, msg)
		}
		if res != nil {
			t.Errorf("%v: got a result %+v, want none", format, res)
		}
	}
}

func TestRenderSaltDiagramAsTXTIsUnsupported(t *testing.T) {
	// Spec scenario "TXT salt diagram": upstream draws it with its generic
	// text output, this release reports that the format is not supported for
	// the type.
	src := "@startsalt\n{\n[OK]\n}\n@endsalt\n"
	for _, format := range []Format{TXT, UTXT} {
		res, err := Render(context.Background(), src, &Options{Format: format})
		if !errors.Is(err, ErrUnsupportedFormat) {
			t.Fatalf("%v: err = %v, want ErrUnsupportedFormat", format, err)
		}
		if msg := err.Error(); !strings.Contains(msg, "TXT output is not supported for salt diagrams") {
			t.Errorf("%v: message %q does not name the format and the diagram type", format, msg)
		}
		if res != nil {
			t.Errorf("%v: got a result %+v, want none", format, res)
		}
	}
}

func TestRenderChenDiagramAsTXTIsUnsupported(t *testing.T) {
	// Spec scenario "TXT Chen diagram": upstream draws it with its generic
	// text output, this release reports that the format is not supported for
	// the type.
	src := "@startchen\nentity CUSTOMER {\n}\n@endchen\n"
	for _, format := range []Format{TXT, UTXT} {
		res, err := Render(context.Background(), src, &Options{Format: format})
		if !errors.Is(err, ErrUnsupportedFormat) {
			t.Fatalf("%v: err = %v, want ErrUnsupportedFormat", format, err)
		}
		if msg := err.Error(); !strings.Contains(msg, "TXT output is not supported for chen_eer diagrams") {
			t.Errorf("%v: message %q does not name the format and the diagram type", format, msg)
		}
		if res != nil {
			t.Errorf("%v: got a result %+v, want none", format, res)
		}
	}
}

func TestRenderJSONDiagramAsTXTIsUnsupported(t *testing.T) {
	// Spec scenario "TXT of a JSON diagram": upstream draws the texts of the
	// boxes with UGraphicTxt, which this release does not have, so the
	// format is reported as not supported for the type.
	src := "@startjson\n{\"a\": 1}\n@endjson\n"
	for _, format := range []Format{TXT, UTXT} {
		res, err := Render(context.Background(), src, &Options{Format: format})
		if !errors.Is(err, ErrUnsupportedFormat) {
			t.Fatalf("%v: err = %v, want ErrUnsupportedFormat", format, err)
		}
		if msg := err.Error(); !strings.Contains(msg, "TXT output is not supported for json diagrams") {
			t.Errorf("%v: message %q does not name the format and the diagram type", format, msg)
		}
		if res != nil {
			t.Errorf("%v: got a result %+v, want none", format, res)
		}
	}
}

func TestRenderDotDiagramAsTXTIsUnsupported(t *testing.T) {
	// Spec scenario "TXT dot diagram": upstream asks dot for -Tatxt and draws
	// its "GraphViz has crashed" text, this release reports that the format
	// is not supported for the type.
	src := "@startdot\ndigraph G {\na -> b\n}\n@enddot\n"
	for _, format := range []Format{TXT, UTXT} {
		res, err := Render(context.Background(), src, &Options{Format: format})
		if !errors.Is(err, ErrUnsupportedFormat) {
			t.Fatalf("%v: err = %v, want ErrUnsupportedFormat", format, err)
		}
		if msg := err.Error(); !strings.Contains(msg, "TXT output is not supported for dot diagrams") {
			t.Errorf("%v: message %q does not name the format and the diagram type", format, msg)
		}
		if res != nil {
			t.Errorf("%v: got a result %+v, want none", format, res)
		}
	}
}
