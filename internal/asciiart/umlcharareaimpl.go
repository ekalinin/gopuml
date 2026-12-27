// SPDX-License-Identifier: MIT
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/asciiart/UmlCharAreaImpl.java
// Derived from PlantUML, (C) Copyright 2009-2024, Arnaud Roques, MIT License.

package asciiart

func (a *CharArea) DrawBoxSimple(x, y, width, height int) {
	right, bottom := x+width-1, y+height-1
	a.DrawHLine('-', y, x+1, right)
	a.DrawHLine('-', bottom, x+1, right)
	a.DrawVLine('|', x, y+1, bottom)
	a.DrawVLine('|', right, y+1, bottom)
	a.drawChar(',', x, y)
	a.drawChar('.', right, y)
	a.drawChar('\x60', x, bottom)
	a.drawChar('\'', right, bottom)
}

func (a *CharArea) DrawStringsLRSimple(lines []string, x, y int) {
	x = max(x, -a.dx)
	for i, line := range lines {
		a.DrawStringLR(line, x, y+i)
	}
}
