// SPDX-License-Identifier: MIT
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/dot/CucaDiagramTxtMaker.java
// Derived from PlantUML, (C) Copyright 2009-2024, Arnaud Roques, MIT License.

package classdiagram

import (
	"context"
	"io"

	"github.com/ekalinin/gopuml/internal/abel"
	"github.com/ekalinin/gopuml/internal/asciiart"
	"github.com/ekalinin/gopuml/internal/export"
	"github.com/ekalinin/gopuml/internal/klimt"
	"github.com/ekalinin/gopuml/internal/klimt/font"
	"github.com/ekalinin/gopuml/internal/posimo"
	"github.com/ekalinin/gopuml/internal/svek"
	"github.com/ekalinin/gopuml/internal/uml"
)

const (
	xPixelPerChar = 5
	yPixelPerChar = 10
)

// exportTxt is CucaDiagramTxtMaker's ASCII path. The layout uses pixels,
// while the drawing truncates positions to whole character cells.
func (d *ClassDiagram) exportTxt(ctx context.Context, w io.Writer, layout svek.Layout) error {
	entities := d.Leafs()
	root := make(posimo.Cluster, len(entities))
	blocks := make(map[*abel.Entity]int, len(entities))
	for i, ent := range entities {
		if err := ctx.Err(); err != nil {
			return err
		}
		b, err := d.measureClass(ent)
		if err != nil {
			return err
		}
		root[i] = b
		blocks[ent] = i
	}

	area := asciiart.NewCharArea()
	if len(root) > 1 {
		var paths []posimo.Path
		for _, link := range d.Links() {
			start, ok1 := blocks[link.Entity1()]
			end, ok2 := blocks[link.Entity2()]
			if ok1 && ok2 {
				paths = append(paths, posimo.Path{
					Start: start, End: end, Length: link.Length(), Invis: link.IsInvis(),
				})
			}
		}
		if err := root.Solve(ctx, paths, layout); err != nil {
			return err
		}
		for _, p := range paths {
			if !p.Invis {
				drawDotPath(p.DotPath, area)
			}
		}
	}
	for i, ent := range entities {
		b := root[i]
		at := area.Translate(int(b.Position.X/xPixelPerChar), int(b.Position.Y/yPixelPerChar))
		d.drawClassSimple(ent, at, b.Width/xPixelPerChar, b.Height/yPixelPerChar)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	err := area.Print(w)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	return err
}

func drawDotPath(path *klimt.DotPath, area *asciiart.CharArea) {
	for _, bez := range path.Beziers() {
		if bez.X1 == bez.X2 {
			area.DrawVLine('|', int(bez.X1/xPixelPerChar), int(bez.Y1/yPixelPerChar), int(bez.Y2/yPixelPerChar))
		} else if bez.Y1 == bez.Y2 {
			area.DrawHLine('-', int(bez.Y1/yPixelPerChar), int(bez.X1/xPixelPerChar), int(bez.X2/xPixelPerChar))
		}
	}
}

// Upstream uses all raw lines whenever either portion is shown.
func (d *ClassDiagram) showMember(ent *abel.Entity) bool {
	return d.ShowPortion(uml.PortionMethod, ent) || d.ShowPortion(uml.PortionField, ent)
}

// measureClass combines getWidth and getHeight. Measurement uses the
// pragma-aware Display split, drawing uses getWithNewlines3.
func (d *ClassDiagram) measureClass(ent *abel.Entity) (posimo.Block, error) {
	width, height := 1, 0
	measure := func(display *klimt.Display) {
		for _, line := range display.AsList() {
			width = max(width, asciiart.WcWidth(line.String()))
		}
		height += display.Size()
	}
	measure(ent.Display())
	if d.showMember(ent) {
		// Upstream's BodierJSon.getRawBody throws UnsupportedOperationException.
		if _, ok := ent.Bodier().(*abel.BodierJSon); ok {
			return posimo.Block{}, &export.NotImplementedError{Format: font.FormatATXT, What: "BodierJSon.getRawBody"}
		}
		for _, member := range ent.Bodier().RawBody() {
			measure(klimt.DisplayWithNewlines(d.Pragma(), member.String()))
		}
	}
	return posimo.Block{Width: (width + 2) * xPixelPerChar, Height: (height + 3) * yPixelPerChar}, nil
}

func (d *ClassDiagram) drawClassSimple(ent *abel.Entity, area *asciiart.CharArea, width, height int) {
	area.DrawBoxSimple(0, 0, width, height)
	lines := make([]string, ent.Display().Size())
	for i, line := range ent.Display().AsList() {
		lines[i] = line.String()
	}
	area.DrawStringsLRSimple(lines, 1, 1)
	if d.showMember(ent) {
		area.DrawHLine('-', 2, 1, width-1)
		y := 3
		for _, member := range ent.Bodier().RawBody() {
			lines := klimt.DisplayWithNewlines3(member.String(), true)
			area.DrawStringsLRSimple(lines, 1, y)
			y += len(lines)
		}
	}
}
