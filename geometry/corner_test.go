package geometry

import (
	"math"
	"reflect"
	"testing"
)

// cnWall is a 0.2 m, 2.5 m wall whose body lies on the inside of the corner
// at (4, 0) when the edges run (0,0)→(4,0) and (4,0)→(4,3): to the left of
// its edge.
func cnWall(id string, a, b [2]float64) PlanWall {
	return PlanWall{ID: id, Edge: [2][2]float64{a, b}, Height: 2.5, Thickness: 0.2, Side: SideRight}
}

func cnInward() (PlanWall, PlanWall) {
	return cnWall("a", [2]float64{0, 0}, [2]float64{4, 0}), cnWall("b", [2]float64{4, 0}, [2]float64{4, 3})
}

// cnL is the plan area of the L the two inward walls cover up to depth d
// from their measured faces.
func cnL(d float64) float64 { return 4*3 - (4-d)*(3-d) }

// cnFootprints returns the plan outline of each built wall, cut at z.
func cnFootprints(t *testing.T, walls []BuiltWall, z float64) []Polygon2D {
	t.Helper()
	var out []Polygon2D
	for _, w := range walls {
		loops := Footprint(w.Wall.Element, z)
		if len(loops) != 1 || loops[0].Role != LoopCut {
			t.Fatalf("%s: footprint %+v, want one cut ring", w.ID, loops)
		}
		out = append(out, Polygon2D{Outer: loops[0].Points})
	}
	return out
}

// cnTiles checks that polys cover want with no overlap: their union and the
// sum of their areas both equal want.
func cnTiles(t *testing.T, polys []Polygon2D, want float64) {
	t.Helper()
	sum := 0.0
	for _, p := range polys {
		sum += math.Abs(signedArea(p.Outer))
	}
	union, ok := UnionArea2D(polys)
	if !ok {
		t.Fatal("UnionArea2D refused the footprints")
	}
	if math.Abs(union-want) > 1e-6 || math.Abs(sum-want) > 1e-6 {
		t.Fatalf("union %.6f, sum %.6f, want both %.6f", union, sum, want)
	}
}

func cnNetVolume(walls []BuiltWall) float64 {
	v := 0.0
	for _, w := range walls {
		v += w.Wall.Quantities.NetVolume
	}
	return v
}

func cnUnjoined(t *testing.T, got Built) PlanCheck {
	t.Helper()
	var out []PlanCheck
	for _, c := range got.Checks {
		if c.Kind == CheckUnjoined {
			out = append(out, c)
		}
	}
	if len(out) != 1 {
		t.Fatalf("unjoined checks %+v, want one", out)
	}
	return out[0]
}

func TestCornerInward(t *testing.T) {
	a, b := cnInward()
	spanA, spanB, err := mitreCorner(a, b, EndB, EndA)
	if err != nil {
		t.Fatal(err)
	}
	if spanA != (wallSpan{4, 0, 3.8}) || spanB != (wallSpan{3, 0.2, 3}) {
		t.Fatalf("spans %+v %+v", spanA, spanB)
	}
	got := fjBuild(t, a, b)
	if v, want := cnNetVolume(got.Walls), cnL(0.2)*2.5; math.Abs(v-want) > 1e-9 {
		t.Fatalf("net volume %v, want %v", v, want)
	}
	if g := got.Walls[0].Wall.Quantities.MeasuredGross; math.Abs(g-10) > 1e-12 {
		t.Fatalf("a's measured gross %v, want 10", g)
	}
	if g, want := got.Walls[0].Wall.Quantities.OtherGross, 3.8*2.5; math.Abs(g-want) > 1e-9 {
		t.Fatalf("a's other gross %v, want %v", g, want)
	}
	cnTiles(t, cnFootprints(t, got.Walls, 1), cnL(0.2))
}

func TestCornerOutward(t *testing.T) {
	a, b := cnInward()
	a.Side, b.Side = SideLeft, SideLeft
	got := fjBuild(t, a, b)
	if v, want := cnNetVolume(got.Walls), 1.44*2.5; math.Abs(v-want) > 1e-9 {
		t.Fatalf("net volume %v, want %v", v, want)
	}
	cnTiles(t, cnFootprints(t, got.Walls, 1), 1.44)
}

func TestCornerUnequal(t *testing.T) {
	a, b := cnInward()
	a.Thickness, b.Thickness = 0.367, 0.15
	spanA, spanB, err := mitreCorner(a, b, EndB, EndA)
	if err != nil {
		t.Fatal(err)
	}
	// The far faces meet at (4 - 0.15, 0.367).
	if math.Abs(spanA.otherEnd-3.85) > 1e-12 || math.Abs(spanB.otherStart-0.367) > 1e-12 ||
		spanA.length != 4 || spanA.otherStart != 0 || spanB.length != 3 || spanB.otherEnd != 3 {
		t.Fatalf("spans %+v %+v", spanA, spanB)
	}
	got := fjBuild(t, a, b)
	cnTiles(t, cnFootprints(t, got.Walls, 1), 12-3.85*(3-0.367))
}

func TestCornerLayered(t *testing.T) {
	a, b := cnInward()
	layers := []float64{0.02, 0.2, 0.02}
	a.Thickness, b.Thickness = 0, 0
	a.Layers, b.Layers = layers, layers
	got := fjBuild(t, a, b)
	if len(got.Walls) != 6 {
		t.Fatalf("%d walls, want 6", len(got.Walls))
	}
	d := 0.0
	for k, l := range layers {
		pair := []BuiltWall{got.Walls[k], got.Walls[3+k]}
		cnTiles(t, cnFootprints(t, pair, 1), cnL(d+l)-cnL(d))
		d += l
	}
	cnTiles(t, cnFootprints(t, got.Walls, 1), cnL(0.24))
}

func TestCornerSidesDisagree(t *testing.T) {
	a, b := cnInward()
	b.Side = SideLeft // a grows inward, b outward
	if _, _, err := mitreCorner(a, b, EndB, EndA); !reflect.DeepEqual(err, &cornerError{Reason: "sides_disagree"}) {
		t.Fatalf("err %v, want sides_disagree", err)
	}
	got := fjBuild(t, a, b)
	c := cnUnjoined(t, got)
	if c.Reason != "sides_disagree" || !reflect.DeepEqual(c.Walls, []string{"a", "b"}) || c.At != [2]float64{4, 0} {
		t.Fatalf("check %+v", c)
	}
	if got.Joins != nil {
		t.Fatalf("joins %+v, want none", got.Joins)
	}
	if va, vb := got.Walls[0].Wall.Quantities.NetVolume, got.Walls[1].Wall.Quantities.NetVolume; math.Abs(va-2) > 1e-12 || math.Abs(vb-1.5) > 1e-12 {
		t.Fatalf("volumes %v %v, want square 2 and 1.5", va, vb)
	}
}

// TestCornerTooSharp: at 16° between the axes the mitre point lies
// 0.2 / sin 8° ≈ 7.2 thicknesses out for equal walls, inside maxMitre; it
// runs past maxMitre of the thinner wall when the two differ enough.
func TestCornerTooSharp(t *testing.T) {
	th := 16 * math.Pi / 180
	a := cnWall("a", [2]float64{0, 0}, [2]float64{4, 0})
	b := cnWall("b", [2]float64{4, 0}, [2]float64{4 - 4*math.Cos(th), 4 * math.Sin(th)})
	a.Thickness, b.Thickness = 0.4, 0.05
	if _, _, err := mitreCorner(a, b, EndB, EndA); !reflect.DeepEqual(err, &cornerError{Reason: "too_sharp"}) {
		t.Fatalf("err %v, want too_sharp", err)
	}
	got := fjBuild(t, a, b)
	if c := cnUnjoined(t, got); c.Reason != "too_sharp" || !reflect.DeepEqual(c.Walls, []string{"a", "b"}) {
		t.Fatalf("check %+v", c)
	}
	if got.Joins != nil {
		t.Fatalf("joins %+v, want none", got.Joins)
	}
	if va, vb := got.Walls[0].Wall.Quantities.NetVolume, got.Walls[1].Wall.Quantities.NetVolume; math.Abs(va-4*0.4*2.5) > 1e-9 || math.Abs(vb-4*0.05*2.5) > 1e-9 {
		t.Fatalf("volumes %v %v, want square", va, vb)
	}
}

func TestCornerHeights(t *testing.T) {
	a, b := cnInward()
	b.Height = 3
	got := fjBuild(t, a, b)
	if len(got.Joins) != 2 {
		t.Fatalf("joins %+v", got.Joins)
	}
	if va, want := got.Walls[0].Wall.Quantities.NetVolume, (4+3.8)/2*0.2*2.5; math.Abs(va-want) > 1e-9 {
		t.Fatalf("a's volume %v, want %v", va, want)
	}
	if vb, want := got.Walls[1].Wall.Quantities.NetVolume, (3+2.8)/2*0.2*3; math.Abs(vb-want) > 1e-9 {
		t.Fatalf("b's volume %v, want %v", vb, want)
	}
}

// TestCornerAndT: b has a corner at its start and a T at its end, against
// w's face y = 3; both cut its far face, which runs from y = 0.2 to y = 3.
func TestCornerAndT(t *testing.T) {
	a, b := cnInward()
	w := cnWall("w", [2]float64{0, 3}, [2]float64{8, 3})
	got := fjBuild(t, a, b, w)
	if vb, want := got.Walls[1].Wall.Quantities.NetVolume, (3+2.8)/2*0.2*2.5; math.Abs(vb-want) > 1e-9 {
		t.Fatalf("b's volume %v, want %v", vb, want)
	}
	if len(got.Joins) != 3 {
		t.Fatalf("joins %+v", got.Joins)
	}
}

// TestCornerParallelAfterSnap: the drawn ends meet at about 153°, but once b's
// start snaps onto a's end the two walls run on in line. Such a corner has no
// mitre point. To get there the snap must turn b by more than minJoinAngle,
// so it is refused as too_short and both walls stay square.
func TestCornerParallelAfterSnap(t *testing.T) {
	a := cnWall("a", [2]float64{0, 0}, [2]float64{4, 0})
	b := cnWall("b", [2]float64{4, 0}, [2]float64{4.015, 0})
	if _, _, err := mitreCorner(a, b, EndB, EndA); !reflect.DeepEqual(err, &cornerError{Reason: "too_sharp"}) {
		t.Fatalf("err %v, want too_sharp", err)
	}
	b.Edge[0] = [2]float64{4, 0.0075}
	got := fjBuild(t, a, b)
	if c := cnUnjoined(t, got); c.Reason != "too_short" {
		t.Fatalf("check %+v", c)
	}
	for _, w := range got.Walls {
		if v := w.Wall.Quantities.NetVolume; math.IsNaN(v) || v <= 0 {
			t.Fatalf("wall %s volume %v", w.ID, v)
		}
	}
}
