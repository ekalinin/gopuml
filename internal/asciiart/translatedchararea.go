// SPDX-License-Identifier: MIT
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/asciiart/TranslatedCharArea.java
// Derived from PlantUML, (C) Copyright 2009-2024, Arnaud Roques, MIT License.

package asciiart

// Translate shares the underlying grid, including its bounds.
func (a *CharArea) Translate(dx, dy int) *CharArea {
	return &CharArea{basicCharArea: a.basicCharArea, dx: a.dx + dx, dy: a.dy + dy}
}
