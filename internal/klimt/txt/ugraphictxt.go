// SPDX-License-Identifier: MIT
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/klimt/drawing/txt/UGraphicTxt.java
// Derived from PlantUML, (C) Copyright 2009-2024, Arnaud Roques, MIT License.

package txt

import (
	"io"
	"unicode/utf16"

	"github.com/ekalinin/gopuml/internal/asciiart"
	"github.com/ekalinin/gopuml/internal/klimt"
	"github.com/ekalinin/gopuml/internal/klimt/color"
	"github.com/ekalinin/gopuml/internal/klimt/font"
)

// UGraphicTxt draws only the text shapes of a graphical layout.
type UGraphicTxt struct {
	klimt.AbstractCommonUGraphic
	area *asciiart.CharArea
}

func NewUGraphicTxt(op *font.RenderOperation) *UGraphicTxt {
	b := &stringBounderDebug{}
	b.Operation = op
	g := &UGraphicTxt{AbstractCommonUGraphic: klimt.NewAbstractCommonUGraphic(b), area: asciiart.NewCharArea()}
	g.SetSelf(g)
	g.BasicCopy(color.Black, color.IdentityMapper)
	return g
}

func (g *UGraphicTxt) CopyUGraphic() klimt.CommonUGraphic {
	copy := &UGraphicTxt{AbstractCommonUGraphic: klimt.NewAbstractCommonUGraphic(g.StringBounder()), area: g.area}
	copy.SetSelf(copy)
	copy.BasicCopyFrom(g.Common())
	return copy
}

func (g *UGraphicTxt) Draw(shape klimt.UShape) {
	text, ok := shape.(*klimt.UText)
	if !ok {
		return
	}
	x := int(g.TranslateX())
	y := int(g.TranslateY()+text.Descent(g.StringBounder())) / 10
	if text.FontConfiguration().ContainsStyle(font.FontStyleWave) {
		// Upstream uses the string length as the absolute end column.
		g.area.DrawHLine('^', y, x, len(utf16.Encode([]rune(text.Text()))))
		y++
	}
	g.area.DrawStringLR(text.Text(), x, y)
}

func (g *UGraphicTxt) WriteToStream(w io.Writer, _ string, _ int) error {
	return g.area.Print(w)
}
