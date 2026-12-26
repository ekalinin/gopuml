// SPDX-License-Identifier: MIT
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/asciiart/BasicCharAreaImpl.java
// Derived from PlantUML, (C) Copyright 2009-2024, Arnaud Roques, MIT License.

package asciiart

import (
	"io"
	"strings"
)

// CharArea is a view of a character grid with its own origin.
type CharArea struct {
	*basicCharArea
	dx, dy int
}

type basicCharArea struct {
	rows  [][]rune
	width int
}

func NewCharArea() *CharArea {
	return &CharArea{basicCharArea: &basicCharArea{}}
}

func (a *CharArea) Width() int  { return a.width }
func (a *CharArea) Height() int { return len(a.rows) }

func (a *CharArea) drawChar(c rune, x, y int) {
	x += a.dx
	y += a.dy
	if x < 0 || y < 0 {
		return
	}
	for len(a.rows) <= y {
		a.rows = append(a.rows, nil)
	}
	row := a.rows[y]
	for len(row) <= x {
		row = append(row, ' ')
	}
	row[x] = c
	a.rows[y] = row
	a.width = max(a.width, x+1)
}

func (a *CharArea) DrawStringLR(s string, x, y int) {
	for _, r := range s {
		a.drawChar(r, x, y)
		x++
		if cellWidth(r) == 2 {
			a.drawChar(0, x, y)
			x++
		}
	}
}

func (a *CharArea) DrawHLine(c rune, y, x1, x2 int) {
	for x := x1; x < x2; x++ {
		a.drawChar(c, x, y)
	}
}

func (a *CharArea) DrawVLine(c rune, x, y1, y2 int) {
	for y := y1; y < y2; y++ {
		a.drawChar(c, x, y)
	}
}

// Print preserves empty rows and pads every row to the full grid width.
func (a *CharArea) Print(w io.Writer) error {
	for _, row := range a.rows {
		var line strings.Builder
		line.Grow(a.width + 1)
		for _, c := range row {
			if c == 0 {
				continue // continuation of a double-width character
			}
			if c >= 0xe100 && c <= 0xe109 {
				c += 0x1d7ce - 0xe100
			}
			line.WriteRune(c)
		}
		for i := len(row); i < a.width; i++ {
			line.WriteByte(' ')
		}
		line.WriteByte('\n')
		n, err := io.WriteString(w, line.String())
		if err != nil {
			return err
		}
		if n != line.Len() {
			return io.ErrShortWrite
		}
	}
	return nil
}
