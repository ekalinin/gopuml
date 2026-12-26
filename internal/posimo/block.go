// SPDX-License-Identifier: MIT
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/posimo/Block.java
// Derived from PlantUML, (C) Copyright 2009-2024, Arnaud Roques, MIT License.

package posimo

import "github.com/ekalinin/gopuml/internal/klimt/geom"

// Block is a fixed-size rectangle in pixels. Solve sets its top left.
type Block struct {
	Width, Height int
	Position      geom.XPoint2D
}
