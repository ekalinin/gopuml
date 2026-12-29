// SPDX-License-Identifier: MIT
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/klimt/drawing/hand/UGraphicHandwritten.java
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/klimt/drawing/hand/ULineHand.java
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/klimt/drawing/hand/URectangleHand.java
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/klimt/drawing/hand/UPolygonHand.java
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/klimt/drawing/hand/UEllipseHand.java
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/klimt/drawing/hand/UDotPathHand.java
// Provenance: plantuml-mit 1.2026.9 net/sourceforge/plantuml/klimt/drawing/hand/UPathHand.java
// Derived from PlantUML, (C) Copyright 2009-2024, Arnaud Roques, MIT License.

package klimt

import (
	"math"

	"github.com/ekalinin/gopuml/internal/jmath"
	"github.com/ekalinin/gopuml/internal/klimt/geom"
)

type uGraphicHandwritten struct {
	UGraphicDelegator
	rnd handRandom
}

// NewUGraphicHandwritten draws shapes with rough outlines on ug. As upstream,
// each applied change starts a new random sequence, while successive drawings
// on the same graphic advance a single sequence.
func NewUGraphicHandwritten(ug UGraphic) UGraphic {
	if g, ok := ug.(CommonUGraphic); ok && g.MatchesProperty("SVG") {
		g.Common().EnlargeClip()
	}
	return &uGraphicHandwritten{UGraphicDelegator: NewUGraphicDelegator(ug), rnd: 424242 ^ handMultiplier}
}

func (g *uGraphicHandwritten) Apply(change UChange) UGraphic {
	return NewUGraphicHandwritten(g.Ug().Apply(change))
}

func (g *uGraphicHandwritten) Draw(shape UShape) {
	switch s := shape.(type) {
	case *ULine:
		p := UPathNone()
		p.MoveTo(0, 0)
		j := handJiggle{variation: 2, rnd: &g.rnd, add: p.LineTo}
		j.lineTo(s.DX(), s.DY())
		shape = p
	case *URectangle:
		shape = g.rectangle(s)
	case *UPolygon:
		shape = g.polygon(s)
	case *UEllipse:
		if s.Start() == 0 && s.Extend() == 0 {
			shape = g.ellipse(s)
		}
	case *DotPath:
		p := UPathNone()
		p.MoveToPoint(s.StartPoint())
		j := handJiggle{start: s.StartPoint(), variation: 2, rnd: &g.rnd, add: p.LineTo}
		for _, curve := range s.beziers {
			j.curveTo(*curve)
		}
		shape = p
	case *UPath:
		shape = g.path(s)
	}
	g.Ug().Draw(shape)
}

func (g *uGraphicHandwritten) rectangle(r *URectangle) *UPolygon {
	w, h := r.Width(), r.Height()
	rx, ry := min(r.Rx()/2, w/2), min(r.Ry()/2, h/2)
	p := NewUPolygon()
	p.AddPoint(rx, 0)
	j := handJiggle{start: p.Point(0), variation: 1.5, rnd: &g.rnd, add: p.AddPoint}
	if rx == 0 && ry == 0 {
		j.lineTo(w, 0)
		j.lineTo(w, h)
		j.lineTo(0, h)
		j.lineTo(0, 0)
	} else {
		j.lineTo(w-rx, 0)
		j.arcTo(-math.Pi/2, 0, w-rx, ry, rx, ry)
		j.lineTo(w, h-ry)
		j.arcTo(0, math.Pi/2, w-rx, h-ry, rx, ry)
		j.lineTo(rx, h)
		j.arcTo(math.Pi/2, math.Pi, rx, h-ry, rx, ry)
		j.lineTo(0, ry)
		j.arcTo(math.Pi, 3*math.Pi/2, rx, ry, rx, ry)
	}
	p.SetDeltaShadow(r.DeltaShadow())
	return p
}

func (g *uGraphicHandwritten) polygon(source *UPolygon) *UPolygon {
	p := NewUPolygon()
	points := source.Points()
	if len(points) == 0 {
		return p
	}
	p.AddPointPt(points[0])
	j := handJiggle{start: points[0], variation: 1.5, rnd: &g.rnd, add: p.AddPoint}
	for _, pt := range points[1:] {
		j.lineTo(pt.X, pt.Y)
	}
	j.lineTo(points[0].X, points[0].Y)
	p.SetDeltaShadow(source.DeltaShadow())
	return p
}

func (g *uGraphicHandwritten) ellipse(e *UEllipse) *UPolygon {
	p := NewUPolygon()
	w, h := e.Width(), e.Height()
	for angle := 0.0; angle < 2*math.Pi; {
		if w == h {
			angle += (10 + float64(g.rnd.nextDouble()*10)) * math.Pi / 180
			variation := 1 + (g.rnd.nextDouble()-0.5)/8
			p.AddPoint(w/2+float64(jmath.Cos(angle)*w*variation/2), h/2+float64(jmath.Sin(angle)*h*variation/2))
		} else {
			angle += math.Pi / 20
			pt := e.PointAtAngle(angle)
			variation := (g.rnd.nextDouble() - 0.5) / 50
			p.AddPoint(pt.X+float64(variation*w), pt.Y+float64(variation*h))
		}
	}
	p.SetDeltaShadow(e.DeltaShadow())
	return p
}

func (g *uGraphicHandwritten) path(source *UPath) *UPath {
	p := UPathNone()
	var last geom.XPoint2D
	for _, segment := range source.Segments() {
		c := segment.Coord()
		switch segment.SegmentType() {
		case geom.SegMoveTo:
			p.MoveTo(c[0], c[1])
		case geom.SegLineTo:
			j := handJiggle{start: last, variation: 4, rnd: &g.rnd, add: p.LineTo}
			j.lineTo(c[0], c[1])
		case geom.SegCubicTo:
			// HandJiggle.appendTo includes the unperturbed start of the curve.
			p.LineToPoint(last)
			j := handJiggle{start: last, variation: 2, rnd: &g.rnd, add: p.LineTo}
			j.curveTo(geom.NewXCubicCurve2D(last.X, last.Y, c[0], c[1], c[2], c[3], c[4], c[5]))
		case geom.SegArcTo:
			p.LineTo(c[5], c[6])
		default:
			return source
		}
		last = geom.NewXPoint2D(c[len(c)-2], c[len(c)-1])
	}
	p.SetDeltaShadow(source.DeltaShadow())
	return p
}
