// SPDX-License-Identifier: MIT
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/posimo/Path.java
// Derived from PlantUML, (C) Copyright 2009-2024, Arnaud Roques, MIT License.

package posimo

import "github.com/ekalinin/gopuml/internal/klimt"

// Path joins two blocks by uid. Invisible paths still affect layout.
type Path struct {
	Start, End int
	Length     int
	Invis      bool
	DotPath    *klimt.DotPath
}
