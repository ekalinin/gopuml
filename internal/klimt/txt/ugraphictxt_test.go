// SPDX-License-Identifier: MIT
// Provenance: original

package txt

import (
	"context"
	"strings"
	"testing"

	"github.com/ekalinin/gopuml/internal/klimt"
	"github.com/ekalinin/gopuml/internal/klimt/color"
	"github.com/ekalinin/gopuml/internal/klimt/font"
)

func TestUGraphicTxt(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	g := NewUGraphicTxt(&font.RenderOperation{Context: ctx})
	fc := klimt.NewFontConfiguration(font.SansSerif(14), color.Black, color.Black, nil)
	g.Draw(klimt.URectangleBuild(300, 200))
	g.Draw(klimt.UTextBuild("A", fc))
	// The font descent moves the baseline past the first 10-pixel row.
	at := g.Apply(klimt.NewUTranslate(1.7, 7))
	at.Draw(klimt.UTextBuild("abcd", fc.Wave(color.Black)))
	var out strings.Builder
	if err := g.WriteToStream(&out, "", 96); err != nil {
		t.Fatal(err)
	}
	if want := "A    \n ^^^ \n abcd\n"; out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
	cancel()
	if at.StringBounder().Context().Err() != context.Canceled {
		t.Error("translated graphic lost the operation context")
	}
}
