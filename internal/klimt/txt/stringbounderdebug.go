// SPDX-License-Identifier: MIT
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/klimt/drawing/debug/StringBounderDebug.java
// Derived from PlantUML, (C) Copyright 2009-2024, Arnaud Roques, MIT License.

package txt

import (
	"unicode/utf16"

	"github.com/ekalinin/gopuml/internal/klimt/font"
)

// UGraphicTxt uses the debug measurer during drawing, even though
// TextBlockExporter measures the whole diagram with TextStringBounder.
type stringBounderDebug struct {
	font.StringBounderDefaults
}

func (*stringBounderDebug) FileFormat() font.FileFormat { return font.FormatDEBUG }

func (*stringBounderDebug) CalculateDimension(f font.UFont, text string) font.Dimension {
	units := utf16.Encode([]rune(text))
	seed := int64(1125899906842597)
	for _, u := range units {
		seed = 31*seed + int64(u)
	}

	// The first nextDouble of java.util.Random(StringUtils.seed(text)).
	const multiplier = 0x5deece66d
	seed ^= multiplier
	next := func(bits uint) int64 {
		seed = (seed*multiplier + 0xb) & (1<<48 - 1)
		return seed >> (48 - bits)
	}
	factor := 0.8 + 0.5*float64(next(26)<<27+next(27))*0x1p-53
	size := f.Size2D()
	return font.Dimension{Width: size * float64(len(units)) * factor, Height: size}
}
