// SPDX-License-Identifier: MIT
// Provenance: original

package asciiart

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestCharArea(t *testing.T) {
	a := NewCharArea()
	box := a.Translate(1, 1).Translate(1, 0)
	box.DrawBoxSimple(0, 0, 6, 3)
	box.DrawStringsLRSimple([]string{"A日B"}, 1, 1)
	a.DrawStringLR("\ue102", 0, 0)
	// Like upstream, reversed segments are empty.
	a.DrawHLine('-', 0, 8, 1)
	a.DrawVLine('|', 0, 4, 1)
	var out strings.Builder
	if err := a.Print(&out); err != nil {
		t.Fatal(err)
	}
	want := "𝟐       \n  ,----.\n  |A日B|\n  \x60----'\n"
	if a.Width() != 8 || a.Height() != 4 || out.String() != want {
		t.Fatalf("got %dx%d %q, want 8x4 %q", a.Width(), a.Height(), out.String(), want)
	}
}

func TestWcWidth(t *testing.T) {
	for s, want := range map[string]int{"": 0, "e\u0301": 1, "\t": -1, "日本": 4, "a😀": 3, "\u303f": 1} {
		if got := WcWidth(s); got != want {
			t.Errorf("WcWidth(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestCharAreaWriteError(t *testing.T) {
	a := NewCharArea()
	a.DrawStringLR("end", 1, 1)
	r, w := io.Pipe()
	r.Close()
	if err := a.Print(w); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("Print: got %v, want ErrClosedPipe", err)
	}
}
