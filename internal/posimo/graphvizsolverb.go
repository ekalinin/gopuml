// SPDX-License-Identifier: MIT
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/posimo/GraphvizSolverB.java
// Derived from PlantUML, (C) Copyright 2009-2024, Arnaud Roques, MIT License.

package posimo

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/ekalinin/gopuml/internal/dot"
	"github.com/ekalinin/gopuml/internal/klimt/color"
	"github.com/ekalinin/gopuml/internal/svek"
)

// Solve is GraphvizSolverB.solve. It fills the positions of the blocks
// and the curves of the paths from the layout engine's SVG.
func (root Cluster) Solve(ctx context.Context, paths []Path, layout svek.Layout) error {
	engine, err := layout.NewEngine()
	if err != nil {
		return err
	}
	src := root.createDotString(paths)
	out, err := engine.Layout(ctx, src)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if err != nil {
		return err
	}
	svg := string(out)
	if layout.Trace != nil {
		layout.Trace(src, svg)
	}
	return root.readSVG(svg, paths)
}

var graphSize = regexp.MustCompile(`<svg\s+width="\d+pt"\s+height="(\d+)pt"`)

func (root Cluster) readSVG(svg string, paths []Path) (err error) {
	// SvgResult throws on malformed coordinates from dot.
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*color.RuntimeError)
			if !ok {
				panic(r)
			}
			err = &dot.FailureError{Reason: "invalid SVG coordinates: " + e.Error()}
		}
	}()
	m := graphSize.FindStringSubmatch(svg)
	if m == nil {
		return &dot.FailureError{Reason: "missing SVG dimensions"}
	}
	height, err := strconv.Atoi(m[1])
	if err != nil {
		return &dot.FailureError{Reason: "invalid SVG height"}
	}
	for i := range root {
		title := fmt.Sprintf("<title>b%d</title>", i)
		_, rest, ok := strings.Cut(svg, title)
		if !ok {
			return &dot.FailureError{Reason: "missing " + title}
		}
		root[i].Position = svek.SVGPosition(rest, float64(height))
	}
	for i, p := range paths {
		title := fmt.Sprintf("<title>b%d&#45;&gt;b%d</title>", p.Start, p.End)
		_, rest, ok := strings.Cut(svg, title)
		if !ok {
			return &dot.FailureError{Reason: "missing " + title}
		}
		_, rest, _ = strings.Cut(rest, ` d="`)
		d, _, ok := strings.Cut(rest, `"`)
		if !ok {
			return &dot.FailureError{Reason: "missing path for " + title}
		}
		paths[i].DotPath = svek.SVGPath(d, float64(height))
	}
	return nil
}
