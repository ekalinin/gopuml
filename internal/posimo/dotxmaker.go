// SPDX-License-Identifier: MIT
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/posimo/DotxMaker.java
// Derived from PlantUML, (C) Copyright 2009-2024, Arnaud Roques, MIT License.

package posimo

import (
	"fmt"
	"strings"

	"github.com/ekalinin/gopuml/internal/jfmt"
)

// createDotString is DotxMaker.createDotString with the separations of
// GraphvizSolverB. Graphviz takes node sizes in inches.
func (root Cluster) createDotString(paths []Path) string {
	var sb strings.Builder
	sb.WriteString("digraph unix {nodesep=0.2;ranksep=0.2;compound=true;")
	for i, b := range root {
		fmt.Fprintf(&sb, `b%d[label="",fixedsize=true,width=%s,height=%s,shape=rect];`, i,
			jfmt.DoubleToString(float64(b.Width)/72), jfmt.DoubleToString(float64(b.Height)/72))
	}
	for _, p := range paths {
		fmt.Fprintf(&sb, "b%d -> b%d [dir=none, arrowhead=none, headclip=true, tailclip=true", p.Start, p.End)
		if p.Length >= 3 {
			fmt.Fprintf(&sb, ",minlen=%d", p.Length-1)
		}
		sb.WriteByte(']')
		if p.Length <= 1 {
			fmt.Fprintf(&sb, "{rank=same; b%d; b%d}", p.Start, p.End)
		}
		sb.WriteByte(';')
	}
	sb.WriteByte('}')
	return sb.String()
}
