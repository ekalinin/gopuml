// SPDX-License-Identifier: MIT
// Provenance: original

package posimo

import (
	"errors"
	"strings"
	"testing"

	"github.com/ekalinin/gopuml/internal/dot"
	"github.com/ekalinin/gopuml/internal/svek"
)

func TestSolve(t *testing.T) {
	root := Cluster{{Width: 35, Height: 40}, {Width: 50, Height: 40}, {Width: 30, Height: 40}}
	paths := []Path{{Start: 0, End: 1, Length: 3}, {Start: 1, End: 2, Length: 1, Invis: true}}
	var src string
	layout := svek.Layout{Engine: &dot.Gogv{}, Trace: func(dotString, _ string) {
		src = dotString
	}}
	if err := root.Solve(t.Context(), paths, layout); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`b0[label="",fixedsize=true,width=0.4861111111111111,height=0.5555555555555556,shape=rect]`,
		"b0 -> b1 [dir=none, arrowhead=none, headclip=true, tailclip=true,minlen=2]",
		"b1 -> b2 [dir=none, arrowhead=none, headclip=true, tailclip=true]{rank=same; b1; b2}",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("missing %q in %s", want, src)
		}
	}
	a, b, c := root[0].Position, root[1].Position, root[2].Position
	if b.Y <= a.Y || b.Y != c.Y || b.X >= c.X {
		t.Errorf("want the second block below the first and the third beside it, got %v", root)
	}
	for _, p := range paths {
		if p.DotPath == nil || len(p.DotPath.Beziers()) == 0 {
			t.Errorf("path has no curves: %v", p)
		}
	}
}

func TestMalformedLayout(t *testing.T) {
	root := Cluster{{Width: 20, Height: 40}}
	for _, svg := range []string{
		`<svg>`,
		`<svg width="28pt" height="48pt"><title>b0</title><polygon points="bad"/>`,
	} {
		if err := root.readSVG(svg, nil); !errors.Is(err, dot.ErrFailed) {
			t.Errorf("readSVG(%q): error %v, want dot failure", svg, err)
		}
	}
}
