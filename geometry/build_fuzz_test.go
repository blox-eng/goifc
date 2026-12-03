package geometry

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"slices"
	"testing"
)

// meshAgrees checks the fuzz property for one built element: every quantity
// is finite and not negative, the mesh is a closed shell, and its volume is
// the expected volume within float32 rounding. Vertices are float32 local to
// the first point, so each is off by up to extent·2⁻²³; the volume can be off
// by that times the surface area. surface bounds the surface area. slack adds
// any known mesh shift: a merged grid line moves an opening edge by up to
// gridSnap.
func meshAgrees(t *testing.T, e Element, want, surface, slack float64, qs ...float64) {
	t.Helper()
	for _, q := range qs {
		if math.IsNaN(q) || math.IsInf(q, 0) || q < 0 {
			t.Fatalf("quantity %v is not a finite non-negative number (all: %v)", q, qs)
		}
	}
	if !isClosedManifold(e.Verts, e.Tris) {
		t.Fatal("mesh is not a closed shell")
	}
	var extent float64
	for _, v := range e.Verts {
		extent = math.Max(extent, math.Abs(float64(v)))
	}
	got, ok := meshVolume(e.Verts, e.Tris)
	tol := 1e-9*want + 4*surface*extent*math.Pow(2, -23) + slack
	if !ok || math.Abs(got-want) > tol {
		t.Fatalf("mesh volume %v (ok %v), want %v ± %v", got, ok, want, tol)
	}
}

// snapSlack bounds the volume a merged grid line can move: every opening edge
// shifts by at most gridSnap through the full thickness. 2·RevealPerimeter
// covers every edge, a door's bottom included.
func snapSlack(q WallQuantities, thickness float64) float64 {
	return 2 * q.RevealPerimeter * gridSnap * thickness
}

func wallSurface(q WallQuantities, thickness float64) float64 {
	return q.MeasuredGross + q.OtherGross + 2*(q.Length+thickness)*thickness + 2*q.Height*thickness + q.RevealPerimeter*thickness
}

func FuzzBuildWall(f *testing.F) {
	z4 := [4]float64{}
	f.Add(0.0, 0.0, 2.40, 0.0, 0.0, 2.60, 0.10, uint8(1), 0.50, 0.0, 0.80, 2.00, 0.0, 0.0, 0.0, 0.0, z4[0], z4[1], z4[2], z4[3], z4[0], z4[1], z4[2], z4[3], z4[0], z4[1], z4[2], z4[3])
	f.Add(1e6, 1e6, 1e6+3, 1e6+1, 3.0, 2.70, 0.20, uint8(2), 1.00, 0.90, 1.20, 1.20, 2.4, 0.9, 0.5, 1.0, z4[0], z4[1], z4[2], z4[3], z4[0], z4[1], z4[2], z4[3], z4[0], z4[1], z4[2], z4[3])
	f.Add(0.0, 0.0, 1000.0, 1.0, 0.0, 3.0, 0.001, uint8(1), 500.0, 1.0, 1.0, 1.0, 0.0, 0.0, 0.0, 0.0, z4[0], z4[1], z4[2], z4[3], z4[0], z4[1], z4[2], z4[3], z4[0], z4[1], z4[2], z4[3])
	// Stacked openings with jambs closer than the grid snap (final review).
	f.Add(0.0, 0.0, 3.0, 0.0, 0.0, 3.0, 0.2, uint8(1), 0.5, 1.2, 0.3, 0.3, 0.50008, 0.0, 0.3, 0.3, 0.50015, 0.7, 0.3, 0.3, z4[0], z4[1], z4[2], z4[3], z4[0], z4[1], z4[2], z4[3])
	// A door beside a niche.
	f.Add(0.0, 0.0, 2.40, 0.0, 0.0, 2.60, 0.10, uint8(2), 0.20, 0.0, 0.70, 2.00, 1.00, 1.20, 0.40, 0.60, z4[0], z4[1], z4[2], z4[3], z4[0], z4[1], z4[2], z4[3], 0.0, 0.08, 0.0, 0.0)
	f.Fuzz(func(t *testing.T, ax, ay, bx, by, base, h, th float64, side uint8, o1, s1, w1, h1, o2, s2, w2, h2, o3, s3, w3, h3, o4, s4, w4, h4, d1, d2, d3, d4 float64) {
		var ops []Opening
		for _, o := range []Opening{{o1, s1, w1, h1, d1}, {o2, s2, w2, h2, d2}, {o3, s3, w3, h3, d3}, {o4, s4, w4, h4, d4}} {
			if o.Width != 0 {
				ops = append(ops, o)
			}
		}
		w, err := BuildWall([2][2]float64{{ax, ay}, {bx, by}}, base, h, th, Side(side), ops)
		if err != nil {
			return
		}
		q := w.Quantities
		meshAgrees(t, w.Element, q.NetVolume, wallSurface(q, th), snapSlack(q, th),
			q.Length, q.Height, q.MeasuredGross, q.MeasuredNet, q.OtherGross, q.OtherNet, q.RevealPerimeter, q.GrossVolume, q.NetVolume)
	})
}

func FuzzBuildRoomWalls(f *testing.F) {
	f.Add(0.0, 0.0, 2.40, 0.0, 2.40, 1.80, 0.0, 1.80, 2.60, 0.10, uint8(1), uint8(0), 0.50, 0.0, 0.80, 2.00)
	f.Add(0.0, 0.0, 4.0, 0.0, 2.0, 2.0, 0.0, 4.0, 2.50, 0.20, uint8(2), uint8(2), 1.0, 0.5, 0.5, 1.0)
	f.Fuzz(func(t *testing.T, x0, y0, x1, y1, x2, y2, x3, y3, h, th float64, side, wall uint8, o, s, w, oh float64) {
		outline := [][2]float64{{x0, y0}, {x1, y1}, {x2, y2}, {x3, y3}}
		ops := make([][]Opening, len(outline))
		ops[int(wall)%len(outline)] = []Opening{{o, s, w, oh, 0}}
		walls, err := BuildRoomWalls(outline, 0, h, th, Side(side), ops)
		if err != nil {
			var pe *PlacementError
			if errors.As(err, &pe) && pe.Wall != int(wall)%len(outline) {
				t.Fatalf("refusal names wall %d, the opening is on wall %d", pe.Wall, int(wall)%len(outline))
			}
			return
		}
		for _, w := range walls {
			q := w.Quantities
			meshAgrees(t, w.Element, q.NetVolume, wallSurface(q, th)+2*th*th*maxMitre, snapSlack(q, th),
				q.Length, q.Height, q.MeasuredGross, q.MeasuredNet, q.OtherGross, q.OtherNet, q.RevealPerimeter, q.GrossVolume, q.NetVolume)
		}
	})
}

func FuzzBuildSlab(f *testing.F) {
	f.Add(0.0, 0.0, 5.0, 0.0, 5.0, 4.0, 0.0, 4.0, 2.0, 2.0, 0.0, 0.20)
	f.Add(1e6, 2e6, 1e6+4, 2e6, 1e6+4, 2e6+2, 1e6+2, 2e6+2, 1e6+2, 2e6+4, 6.0, 0.25)
	f.Fuzz(func(t *testing.T, x0, y0, x1, y1, x2, y2, x3, y3, x4, y4, z, th float64) {
		s, err := BuildSlab([][2]float64{{x0, y0}, {x1, y1}, {x2, y2}, {x3, y3}, {x4, y4}}, z, th)
		if err != nil {
			return
		}
		q := s.Quantities
		meshAgrees(t, s.Element, q.Volume, 2*q.Area+q.Perimeter*th, 0, q.Area, q.Perimeter, q.Volume)
	})
}

func FuzzBuildSlabPolygon(f *testing.F) {
	f.Add(2.0, 2.0, 4.5, 2.0, 4.5, 3.2, 2.0, 3.2)
	f.Add(1.0, 1.0, 9.0, 1.0, 9.0, 7.0, 1.0, 7.0)
	f.Add(2.0, 2.0, 4.0, 2.0, 3.0, 3.0, 3.0, 6.0)
	f.Fuzz(func(t *testing.T, x0, y0, x1, y1, x2, y2, x3, y3 float64) {
		hole := [][2]float64{{x0, y0}, {x1, y1}, {x2, y2}, {x3, y3}}
		for _, p := range hole {
			for _, c := range p {
				if math.IsNaN(c) || math.Abs(c) > 1e3 {
					t.Skip()
				}
			}
		}
		const thickness = 0.2
		s, err := BuildSlabPolygon(Polygon2D{
			Outer: [][2]float64{{0, 0}, {10, 0}, {10, 8}, {0, 8}},
			Holes: [][][2]float64{hole},
		}, 3, thickness)
		if err != nil {
			return
		}
		var twice float64
		for i, p := range hole {
			n := hole[(i+1)%len(hole)]
			twice += p[0]*n[1] - n[0]*p[1]
		}
		q := s.Quantities
		if want := 80 - math.Abs(twice)/2; math.Abs(q.Area-want) > 1e-9*80 {
			t.Fatalf("area %v, want %v", q.Area, want)
		}
		if math.Abs(q.Volume-q.Area*thickness) > 1e-9*q.Volume {
			t.Fatalf("volume %v, want area %v × thickness", q.Volume, q.Area)
		}
		meshAgrees(t, s.Element, q.Volume, 2*q.Area+(q.Perimeter+q.HolePerimeter)*thickness, 0,
			q.Area, q.Perimeter, q.HolePerimeter, q.Volume)
	})
}

func FuzzBuildSlabLayers(f *testing.F) {
	f.Add(0.0, 0.0, 5.0, 0.0, 5.0, 4.0, 0.0, 4.0, 2.0, 2.0, 0.0, 0.05, 0.20, 0.0)
	f.Add(1e6, 2e6, 1e6+4, 2e6, 1e6+4, 2e6+2, 1e6+2, 2e6+2, 1e6+2, 2e6+4, 6.0, 0.02, 0.25, 0.01)
	f.Fuzz(func(t *testing.T, x0, y0, x1, y1, x2, y2, x3, y3, x4, y4, z, t1, t2, t3 float64) {
		var layers []float64
		for _, th := range []float64{t1, t2, t3} {
			if th != 0 {
				layers = append(layers, th)
			}
		}
		slabs, err := BuildSlabLayers([][2]float64{{x0, y0}, {x1, y1}, {x2, y2}, {x3, y3}, {x4, y4}}, z, layers)
		if err != nil {
			return
		}
		var vol, total float64
		for k, s := range slabs {
			q := s.Quantities
			meshAgrees(t, s.Element, q.Volume, 2*q.Area+q.Perimeter*layers[k], 0, q.Area, q.Perimeter, q.Volume)
			vol += q.Volume
			total += layers[k]
		}
		if a := slabs[0].Quantities.Area; !nearRel(vol, a*total, 1e-9) {
			t.Fatalf("layer volumes sum to %v, want area·thickness %v", vol, a*total)
		}
	})
}

// layersExplain reports whether a layered build may fail where the whole one
// built: a layer input error, a layer sliver, or the summed mesh cap.
func layersExplain(err error, layers []float64) bool {
	if _, lerr := checkLayers(layers); lerr != nil {
		return true
	}
	var pe *PlacementError
	return errors.Is(err, errTooMuchMesh) || (errors.As(err, &pe) && pe.Reason == ReasonLayerSliver)
}

func FuzzBuildWallLayers(f *testing.F) {
	f.Add(0.0, 0.0, 3.0, 0.0, 0.0, 2.50, 0.015, 0.175, 0.10, uint8(1), 1.00, 0.90, 1.20, 1.20, 0.0, 1.0, 1.0, 0.5, 0.5, 0.10)
	f.Add(1e6, 1e6, 1e6+3, 1e6+1, 3.0, 2.70, 0.02, 0.2, 0.0, uint8(2), 0.40, 0.0, 0.80, 2.0, 0.0, 1.8, 1.0, 0.5, 0.5, 0.02)
	f.Add(0.0, 0.0, 3.0, 0.0, 0.0, 2.50, 0.015, 0.175, 0.10, uint8(1), 0.20, 1.0, 0.5, 0.5, 0.19, 1.0, 1.0, 0.5, 0.5, 0.0155)
	// A niche back 5e-10 m past a boundary snaps onto it (review, #151).
	f.Add(0.0, 0.0, 3.0, 0.0, 0.0, 2.50, 0.01, 0.01, 0.0, uint8(1), 0.5, 0.5, 2.0, 1.5, 0.0100000005, 0.0, 0.0, 0.0, 0.0, 0.0)
	f.Fuzz(func(t *testing.T, ax, ay, bx, by, base, h, t1, t2, t3 float64, side uint8, o1, s1, w1, h1, d1, o2, s2, w2, h2, d2 float64) {
		var layers []float64
		for _, th := range []float64{t1, t2, t3} {
			if th != 0 {
				layers = append(layers, th)
			}
		}
		var ops []Opening
		for _, o := range []Opening{{o1, s1, w1, h1, d1}, {o2, s2, w2, h2, d2}} {
			if o.Width != 0 {
				ops = append(ops, o)
			}
		}
		edge := [2][2]float64{{ax, ay}, {bx, by}}
		var total float64
		for _, th := range layers {
			total += th
		}
		whole, werr := BuildWall(edge, base, h, total, Side(side), ops)
		ws, err := BuildWallLayers(edge, base, h, layers, Side(side), ops)
		switch {
		case err != nil && werr == nil:
			if !layersExplain(err, layers) {
				t.Fatalf("layered build refused what the whole wall built: %v", err)
			}
			return
		case err == nil && werr != nil:
			t.Fatalf("layered build placed what the whole wall refused: %v", werr)
		case err != nil:
			return
		}
		var vol, backs float64
		for k, w := range ws {
			q := w.Quantities
			meshAgrees(t, w.Element, q.NetVolume, wallSurface(q, layers[k]), snapSlack(q, layers[k]),
				q.Length, q.Height, q.MeasuredGross, q.MeasuredNet, q.OtherGross, q.OtherNet, q.RevealPerimeter, q.GrossVolume, q.NetVolume)
			vol += q.NetVolume
			backs += q.NicheBack
		}
		wq := whole.Quantities
		// A niche back within onBoundary of a boundary is cut to it exactly.
		var area float64
		for _, o := range ops {
			area += o.Width * o.Height
		}
		if math.Abs(vol-wq.NetVolume) > 1e-9*wq.NetVolume+1e-12+onBoundary*area || math.Abs(backs-wq.NicheBack) > 1e-9*wq.NicheBack+1e-12 {
			t.Fatalf("layers sum to volume %v, niche back %v; whole wall %v, %v", vol, backs, wq.NetVolume, wq.NicheBack)
		}
	})
}

func FuzzBuildRoomWallLayers(f *testing.F) {
	f.Add(0.0, 0.0, 4.0, 0.0, 4.0, 4.0, 0.0, 4.0, 2.50, 0.015, 0.20, 0.10, uint8(1), uint8(0), 1.0, 0.0, 0.8, 2.0, 0.0)
	f.Add(0.0, 0.0, 4.0, 0.0, 2.0, 2.0, 0.0, 4.0, 2.50, 0.02, 0.18, 0.0, uint8(2), uint8(2), 1.0, 0.5, 0.5, 1.0, 0.1)
	f.Fuzz(func(t *testing.T, x0, y0, x1, y1, x2, y2, x3, y3, h, t1, t2, t3 float64, side, wall uint8, o, s, w, oh, d float64) {
		var layers []float64
		var total float64
		for _, th := range []float64{t1, t2, t3} {
			if th != 0 {
				layers = append(layers, th)
				total += th
			}
		}
		outline := [][2]float64{{x0, y0}, {x1, y1}, {x2, y2}, {x3, y3}}
		ops := make([][]Opening, len(outline))
		ops[int(wall)%len(outline)] = []Opening{{o, s, w, oh, d}}
		whole, werr := BuildRoomWalls(outline, 0, h, total, Side(side), ops)
		rooms, err := BuildRoomWallLayers(outline, 0, h, layers, Side(side), ops)
		switch {
		case err != nil && werr == nil:
			if !layersExplain(err, layers) {
				t.Fatalf("layered room refused what the whole room built: %v", err)
			}
			return
		case err == nil && werr != nil:
			t.Fatalf("layered room placed what the whole room refused: %v", werr)
		case err != nil:
			return
		}
		for i, ws := range rooms {
			var vol float64
			for k, lw := range ws {
				q := lw.Quantities
				meshAgrees(t, lw.Element, q.NetVolume, wallSurface(q, layers[k])+2*total*total*maxMitre, snapSlack(q, layers[k]),
					q.Length, q.Height, q.MeasuredGross, q.MeasuredNet, q.OtherGross, q.OtherNet, q.RevealPerimeter, q.GrossVolume, q.NetVolume)
				vol += q.NetVolume
			}
			// Each inner face end may snap by under gridSnap at each wall end.
			// and a niche back within onBoundary of a boundary is cut to it.
			snap := 2*float64(len(layers)-1)*gridSnap*total*h + onBoundary*w*oh
			if want := whole[i].Quantities.NetVolume; math.Abs(vol-want) > 1e-9*want+1e-12+snap {
				t.Fatalf("wall %d: layers sum to %v m³, whole wall %v", i, vol, want)
			}
		}
	})
}

func FuzzWritePreviewSVG(f *testing.F) {
	f.Add(4.0, 3.0, 4.0, 3.0, 2.7, 0.2, uint8(1), 1.0, 0.9, 1.2, 1.4, 0.0)
	f.Add(6.0, 2.0, 3.0, 5.0, 2.5, 0.3, uint8(2), 0.5, 0.0, 0.9, 2.1, 0.0)
	f.Add(1e3, 1.0, 2.0, 1e3, 3.0, 0.1, uint8(1), 0.2, 1.0, 0.4, 0.4, 0.05)
	f.Fuzz(func(t *testing.T, x1, y1, x2, y2, h, th float64, side uint8, o, s, w, oh, depth float64) {
		outline := [][2]float64{{0, 0}, {x1, 0}, {x2, y2}, {0, y1}}
		ops := make([][]Opening, len(outline))
		ops[0] = []Opening{{o, s, w, oh, depth}}
		walls, err := BuildRoomWalls(outline, 0, h, th, Side(side), ops)
		if err != nil {
			return
		}
		var buf bytes.Buffer
		d, err := WritePreviewSVG(&buf, walls, nil)
		if err != nil {
			if d != "" || buf.Len() != 0 {
				t.Fatalf("error %v with detail %q and %d bytes written", err, d, buf.Len())
			}
			return
		}
		if d != DetailExact && d != DetailBoxes {
			t.Fatalf("detail %q, want exact or boxes", d)
		}
		dec := xml.NewDecoder(&buf)
		found := false
		for {
			tok, err := dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("output is not XML: %v", err)
			}
			if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "svg" {
				for _, a := range se.Attr {
					if a.Name.Local == "data-detail" {
						found = true
						if a.Value != string(d) {
							t.Fatalf("data-detail %q, returned %q", a.Value, d)
						}
					}
				}
			}
		}
		if !found {
			t.Fatal("the svg root has no data-detail")
		}
	})
}

func FuzzBuildPlan(f *testing.F) {
	f.Add(4.0, 2.5, 0.2, 2.0, 3.0, 0.1, uint8(0))
	f.Add(4.0, 2.5, 0.2, 2.0, -3.0, 0.1, uint8(1))
	f.Add(1e6, 3.0, 0.3, 5e5, 2.0, 0.05, uint8(1))
	f.Fuzz(func(t *testing.T, l, h, th, px, py, pth float64, end uint8) {
		through := PlanWall{ID: "T", Edge: [2][2]float64{{0, 0}, {l, 0}}, Height: h, Thickness: th, Side: SideLeft}
		partition := PlanWall{ID: "P", Edge: [2][2]float64{{px, py}, {px, 0}}, Height: h, Thickness: pth, Side: SideLeft}
		e := EndB
		if end%2 == 1 {
			e = EndA
			partition.Edge = [2][2]float64{{px, 0}, {px, py}}
		}
		partition.Joins = []Join{{End: e, Wall: "T"}}
		b, err := BuildPlan(Plan{Walls: []PlanWall{through, partition}})
		if err != nil {
			return
		}
		q := builtWall(t, b, "T").Quantities
		if q.MeasuredJoins+q.OtherJoins > q.MeasuredGross+q.OtherGross+1e-9*(q.MeasuredGross+q.OtherGross) {
			t.Fatalf("joins %v + %v exceed gross %v + %v", q.MeasuredJoins, q.OtherJoins, q.MeasuredGross, q.OtherGross)
		}
		// T has no openings, so each face's net is its gross less its joins.
		if tol := 1e-9 * q.MeasuredGross; math.Abs(q.MeasuredNet-(q.MeasuredGross-q.MeasuredJoins)) > tol ||
			math.Abs(q.OtherNet-(q.OtherGross-q.OtherJoins)) > tol {
			t.Fatalf("net %v, %v; want gross less joins: %v − %v, %v − %v",
				q.MeasuredNet, q.OtherNet, q.MeasuredGross, q.MeasuredJoins, q.OtherGross, q.OtherJoins)
		}
		for _, w := range b.Walls {
			wq := w.Wall.Quantities
			if tol := 1e-9 * wq.Length; wq.MeasuredFloorLine < -tol || wq.MeasuredFloorLine > wq.Length+tol ||
				wq.OtherFloorLine < -tol || wq.OtherFloorLine > wq.OtherGross/wq.Height+tol {
				t.Fatalf("wall %s: floor lines %v, %v outside [0, %v], [0, %v]", w.ID, wq.MeasuredFloorLine, wq.OtherFloorLine, wq.Length, wq.OtherGross/wq.Height)
			}
			for _, v := range []float64{wq.Length, wq.MeasuredGross, wq.MeasuredNet, wq.OtherGross, wq.OtherNet, wq.MeasuredJoins, wq.OtherJoins, wq.GrossVolume, wq.NetVolume} {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					t.Fatalf("wall %s has a non-finite quantity: %+v", w.ID, wq)
				}
			}
		}
	})
}

// FuzzBuildRoofLayers builds a two-layer roof over up to six points; a point
// that repeats the one before is dropped, so shorter outlines are reachable.
// Bit i of gables makes edge i a gable end. Seeds are in testdata.
func FuzzBuildRoofLayers(f *testing.F) {
	f.Fuzz(func(t *testing.T, x0, y0, x1, y1, x2, y2, x3, y3, x4, y4, x5, y5 float64, gables uint8, pitch, overhang float64) {
		var outline [][2]float64
		for _, p := range [][2]float64{{x0, y0}, {x1, y1}, {x2, y2}, {x3, y3}, {x4, y4}, {x5, y5}} {
			for _, c := range p {
				if math.IsNaN(c) || math.Abs(c) > 1e3 {
					t.Skip()
				}
			}
			if len(outline) == 0 || p != outline[len(outline)-1] {
				outline = append(outline, p)
			}
		}
		spec := RoofSpec{Pitch: pitch, Overhang: overhang, Eaves: 3}
		for i := range min(len(outline), 6) {
			if gables&(1<<i) != 0 {
				spec.Gables = append(spec.Gables, i)
			}
		}
		layers := []float64{0.05, 0.15}
		roofs, err := BuildRoofLayers(outline, spec, layers)
		if err != nil {
			var re *RoofError
			if !errors.As(err, &re) && !errors.Is(err, ErrTooLarge) && checkOutline(outline) == nil {
				t.Fatalf("refusal %v is not a roof, size or outline refusal", err)
			}
			return
		}
		if len(roofs) != len(layers) {
			t.Fatalf("%d roofs for %d layers", len(roofs), len(layers))
		}
		c := math.Cos(pitch * math.Pi / 180)
		var area, eaves, perim float64
		gable := make([]bool, len(outline))
		for _, g := range spec.Gables {
			gable[g] = true
		}
		o := outline[0]
		for i, p := range outline {
			n := outline[(i+1)%len(outline)]
			area += (p[0]-o[0])*(n[1]-o[1]) - (n[0]-o[0])*(p[1]-o[1])
			if !gable[i] {
				eaves += math.Hypot(n[0]-p[0], n[1]-p[1])
			}
			perim += math.Hypot(n[0]-p[0], n[1]-p[1])
		}
		area = math.Abs(area) / 2
		// A point the roof joins as a jog moves the plan by under gridSnap,
		// and shortens a path by at most twice that.
		join := gridSnap * perim
		first := roofs[0].Quantities
		for k, r := range roofs {
			q := r.Quantities
			if !nearRel(q.SlopeArea, q.PlanArea/c, 1e-9) || !nearRel(q.Volume, q.PlanArea*layers[k]/c, 1e-9) {
				t.Fatalf("layer %d: slope area %v, volume %v for plan area %v, cos %v", k, q.SlopeArea, q.Volume, q.PlanArea, c)
			}
			if q.PlanArea < area*(1-1e-9)-join || overhang == 0 && math.Abs(q.PlanArea-area) > 1e-9*area+join {
				t.Fatalf("plan area %v, outline area %v, overhang %v", q.PlanArea, area, overhang)
			}
			if overhang == 0 && math.Abs(q.Eaves-eaves) > 1e-9*eaves+2*gridSnap*float64(len(outline)) {
				t.Fatalf("eaves %v, want the sloped edges' %v", q.Eaves, eaves)
			}
			a, b := first, q
			a.Volume, b.Volume = 0, 0
			if a != b {
				t.Fatalf("layer %d quantities %+v differ from layer 0's %+v beyond volume", k, q, first)
			}
			if len(r.Planes) == 0 {
				t.Fatal("no sloped planes")
			}
			meshAgrees(t, r.Element, q.Volume, 2*q.SlopeArea+2*q.PlanArea, 0,
				q.SlopeArea, q.PlanArea, q.Volume, q.Eaves, q.Ridge, q.Hip, q.Valley, q.Verge, q.Top)
			roofTrue(t, r, ringSize(outline), pitch)
		}
	})
}

// foundJoinsWalls turns fuzzed bytes into 2 to 8 walls on a 0.25 m grid: four
// bytes of coordinates, one of side and thickness each.
func foundJoinsWalls(data []byte) []PlanWall {
	n := len(data) / 6
	if n < 2 {
		return nil
	}
	n = min(n, 8)
	walls := make([]PlanWall, n)
	for i := range walls {
		d := data[i*6 : i*6+6]
		pt := func(b byte) float64 { return float64(b%33) * 0.25 }
		walls[i] = PlanWall{
			ID:        fmt.Sprintf("w%d", i+1),
			Edge:      [2][2]float64{{pt(d[0]), pt(d[1])}, {pt(d[2]), pt(d[3])}},
			Height:    2.5,
			Thickness: []float64{0.1, 0.2, 0.3}[int(d[5]>>1)%3],
			Side:      Side(d[4]%2) + SideLeft,
		}
	}
	return walls
}

func wallEnd(w PlanWall, e End) (p, away [2]float64) {
	if e == EndA {
		return w.Edge[0], [2]float64{w.Edge[1][0] - w.Edge[0][0], w.Edge[1][1] - w.Edge[0][1]}
	}
	return w.Edge[1], [2]float64{w.Edge[0][0] - w.Edge[1][0], w.Edge[0][1] - w.Edge[1][1]}
}

// endAccounted reports whether FindJoins said something about one wall end: a
// join, a check that names the wall, or a straight run through the end.
func endAccounted(walls []PlanWall, i int, e End, got Built) bool {
	id := walls[i].ID
	for _, j := range got.Joins {
		if j.Wall == id && j.End == e {
			return true
		}
	}
	for _, c := range got.Checks {
		if c.Kind == CheckOverlap || c.Kind == CheckSliver || c.Kind == CheckOpenRing {
			continue
		}
		if slices.Contains(c.Walls, id) {
			return true
		}
	}
	p, away := wallEnd(walls[i], e)
	for k, o := range walls {
		for _, oe := range []End{EndA, EndB} {
			if k == i || math.Hypot(o.Edge[1][0]-o.Edge[0][0], o.Edge[1][1]-o.Edge[0][1]) <= joinTol {
				continue
			}
			q, oaway := wallEnd(o, oe)
			if math.Hypot(p[0]-q[0], p[1]-q[1]) > joinTol {
				continue
			}
			cos := (away[0]*oaway[0] + away[1]*oaway[1]) / (math.Hypot(away[0], away[1]) * math.Hypot(oaway[0], oaway[1]))
			if cos < -0.96 {
				return true
			}
		}
	}
	return false
}

func FuzzFindJoins(f *testing.F) {
	seed := func(walls ...[6]byte) {
		var b []byte
		for _, w := range walls {
			b = append(b, w[:]...)
		}
		f.Add(b)
	}
	// Coordinates are quarter metres: 16 is 4 m.
	seed([6]byte{0, 0, 16, 0, 1, 2}, [6]byte{16, 0, 16, 12, 1, 2})                                                           // a corner
	seed([6]byte{0, 0, 16, 0, 1, 2}, [6]byte{16, 0, 32, 0, 1, 2})                                                            // a straight run
	seed([6]byte{0, 0, 16, 0, 1, 2}, [6]byte{16, 0, 16, 12, 1, 2}, [6]byte{16, 0, 32, 0, 1, 2}, [6]byte{16, 0, 16, 8, 2, 2}) // a crowded corner
	seed([6]byte{0, 0, 32, 0, 1, 2}, [6]byte{16, 0, 16, 12, 1, 2})                                                           // a T
	seed([6]byte{0, 0, 16, 0, 1, 2}, [6]byte{16, 0, 32, 0, 1, 2}, [6]byte{16, 0, 16, 12, 1, 2})                              // a split-run T
	seed([6]byte{0, 0, 16, 0, 1, 2}, [6]byte{16, 1, 16, 12, 1, 2})                                                           // an open end
	seed([6]byte{0, 0, 16, 0, 1, 2}, [6]byte{16, 0, 16, 12, 1, 2}, [6]byte{16, 12, 0, 12, 1, 2}, [6]byte{0, 12, 0, 0, 1, 2}) // a closed room
	seed([6]byte{0, 0, 16, 0, 1, 2}, [6]byte{8, 0, 24, 0, 1, 2})                                                             // an overlap
	f.Fuzz(func(t *testing.T, data []byte) {
		walls := foundJoinsWalls(data)
		if walls == nil {
			return
		}
		if _, err := BuildPlan(Plan{Walls: walls}); err != nil {
			return
		}
		got, err := BuildPlan(Plan{Walls: walls, FindJoins: true})
		if err != nil {
			t.Fatalf("builds without FindJoins, not with it: %v", err)
		}
		again, err := BuildPlan(Plan{Walls: walls, FindJoins: true})
		if err != nil || !reflect.DeepEqual(got, again) {
			t.Fatalf("two runs differ (err %v)", err)
		}
		for _, s := range got.Spaces {
			if !(s.Quantities.Area >= minSpaceArea) {
				t.Fatalf("space %s has area %v", s.ID, s.Quantities.Area)
			}
		}
		for i, w := range walls {
			if math.Hypot(w.Edge[1][0]-w.Edge[0][0], w.Edge[1][1]-w.Edge[0][1]) <= joinTol {
				continue
			}
			for _, e := range []End{EndA, EndB} {
				if !endAccounted(walls, i, e, got) {
					t.Fatalf("end %d of %s is in no join and no check\njoins %+v\nchecks %+v", e, w.ID, got.Joins, got.Checks)
				}
			}
		}
	})
}
