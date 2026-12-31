// SPDX-License-Identifier: MIT
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/klimt/drawing/hand/HandJiggle.java
// Derived from PlantUML, (C) Copyright 2009-2024, Arnaud Roques, MIT License.

package klimt

import (
	"math"

	"github.com/ekalinin/gopuml/internal/jmath"
	"github.com/ekalinin/gopuml/internal/klimt/geom"
)

// handRandom is the state of java.util.Random used by the hand drawing.
type handRandom uint64

const handMultiplier = 0x5deece66d

func (r *handRandom) next(bits uint) uint64 {
	*r = (*r*handMultiplier + 0xb) & (1<<48 - 1)
	return uint64(*r) >> (48 - bits)
}

func (r *handRandom) nextDouble() float64 {
	return float64(r.next(26)<<27+r.next(27)) * 0x1p-53
}

// handJiggle emits the perturbed points directly to the destination polygon
// or path. The caller supplies the initial point (a move or a line).
type handJiggle struct {
	start     geom.XPoint2D
	variation float64
	rnd       *handRandom
	add       func(x, y float64)
}

func (j *handJiggle) lineTo(x, y float64) {
	distance := j.start.DistanceXY(x, y)
	if distance < 0.001 {
		return
	}
	segments := int32(jmath.Round(distance / 10))
	variation := j.variation
	if segments < 5 {
		segments = 5
		variation /= 3
	}
	dx, dy := x-j.start.X, y-j.start.Y
	stepX, stepY := dx/float64(segments), dy/float64(segments)
	fx, fy := math.Abs(dx)/distance, math.Abs(dy)/distance
	for s := range segments {
		px := float64(stepX*float64(s)) + j.start.X
		py := float64(stepY*float64(s)) + j.start.Y
		offset := (j.rnd.nextDouble() - 0.5) * variation
		j.add(px-float64(offset*fy), py-float64(offset*fx))
	}
	j.add(x, y)
	j.start = geom.NewXPoint2D(x, y)
}

func (j *handJiggle) arcTo(a0, a1, cx, cy, rx, ry float64) {
	for _, angle := range [...]float64{(a0 + a1) / 2, a1} {
		j.lineTo(cx+float64(jmath.Cos(angle)*rx), cy+float64(jmath.Sin(angle)*ry))
	}
}

func (j *handJiggle) curveTo(curve geom.XCubicCurve2D) {
	if curve.Flatness() > 0.1 && curve.Length() > 20 {
		left, right := curve.Subdivide()
		j.curveTo(left)
		j.curveTo(right)
		return
	}
	j.lineTo(curve.X2, curve.Y2)
}
