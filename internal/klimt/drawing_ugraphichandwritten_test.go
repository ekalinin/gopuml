// SPDX-License-Identifier: MIT
// Provenance: original

package klimt

import (
	"testing"

	"github.com/ekalinin/gopuml/internal/klimt/geom"
)

type handRecorder struct {
	*UGraphicNull
	svg   bool
	shape UShape
}

func (r *handRecorder) Draw(shape UShape) { r.shape = shape }

func (r *handRecorder) MatchesProperty(name string) bool { return r.svg && name == "SVG" }

func TestHandwrittenShapes(t *testing.T) {
	triangle := NewUPolygon()
	triangle.AddPoint(1, 2)
	triangle.AddPoint(7, 20)
	triangle.AddPoint(50, 40)
	dot := DotPathFromBeziers([]geom.XCubicCurve2D{geom.NewXCubicCurve2D(1, 2, 25, 80, 45, 70, 91, 12)})
	path := UPathNone()
	path.MoveTo(8, 10)
	path.LineTo(1, 2)
	path.CubicTo(25, 80, 45, 70, 91, 12)
	path.ArcTo(12, 15, 0, 1, 1, 90, 11)

	// Point counts and coordinates from the *Hand classes in PlantUML MIT
	// 1.2026.9 with a fresh Random(424242) for each shape.
	for _, tt := range []struct {
		name         string
		shape        UShape
		count, index int
		x, y         float64
	}{
		{"line", NewULine(-60, 80), 12, 1, 0.22419409469849222, 0.16814557102386915},
		{"rectangle", URectangleBuild(70, 30), 29, 10, 69.97728114521469, 6},
		{"rounded", URectangleBuild(70, 30).Rounded(12), 75, 8, 63.94559597432881, -0.1313429366230775},
		{"triangle", triangle, 20, 18, 9.208484715627801, 8.387256606993738},
		{"circle", UEllipseBuild(20, 20), 26, 13, 0.19056403062278626, 7.037275071740315},
		{"ellipse", UEllipseBuild(40, 25), 40, 20, -0.111662222834783, 10.3208845551646},
		{"dot", dot, 67, 33, 42.06849696840186, 56.629537673914555},
		{"path", path, 75, 8, 0.96718011337989, 1.989238705517778},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := &handRecorder{UGraphicNull: NewUGraphicNull()}
			var shadow float64
			switch tt.shape.(type) {
			case *URectangle, *UPolygon, *UEllipse, *UPath:
				shadow = 3
				tt.shape.(Shadowable).SetDeltaShadow(shadow)
			}
			NewUGraphicHandwritten(r).Draw(tt.shape)
			var pts []geom.XPoint2D
			switch s := r.shape.(type) {
			case *UPolygon:
				pts = s.Points()
			case *UPath:
				for i, seg := range s.Segments() {
					want := geom.SegLineTo
					if i == 0 {
						want = geom.SegMoveTo
					}
					if seg.SegmentType() != want {
						t.Fatalf("unexpected segment %d: %s", i, seg)
					}
					pts = append(pts, geom.NewXPoint2D(seg.Coord()[0], seg.Coord()[1]))
				}
			default:
				t.Fatalf("unexpected shape %T", r.shape)
			}
			if len(pts) != tt.count {
				t.Fatalf("got %d points, want %d", len(pts), tt.count)
			}
			if got := pts[tt.index]; !(got.DistanceXY(tt.x, tt.y) < 1e-12) {
				t.Errorf("point %d: got %v, want (%g,%g)", tt.index, got, tt.x, tt.y)
			}
			if got := r.shape.(Shadowable).DeltaShadow(); got != shadow {
				t.Errorf("shadow %g, want %g", got, shadow)
			}
		})
	}
}

func TestHandwrittenApplyRestartsSequence(t *testing.T) {
	var log []string
	g := NewUGraphicHandwritten(newRecUG(&log))
	g.Draw(ULineV(80))
	g.Draw(ULineV(80))
	g.Apply(UTranslateNone()).Draw(ULineV(80))
	if len(log) != 3 || log[0] == log[1] || log[0] != log[2] {
		t.Fatalf("draws and Apply: %v", log)
	}
}

func TestHandwrittenClipAndPassthrough(t *testing.T) {
	for _, svg := range []bool{false, true} {
		r := &handRecorder{UGraphicNull: NewUGraphicNull(), svg: svg}
		g := NewUGraphicHandwritten(r)
		if r.enlargeClip != svg {
			t.Errorf("enlargeClip=%v for SVG=%v", r.enlargeClip, svg)
		}
		for _, shape := range []UShape{NewUEllipse(20, 20, 0, 90), &UPixel{}} {
			g.Draw(shape)
			if r.shape != shape {
				t.Errorf("changed %T", shape)
			}
		}
	}
}
