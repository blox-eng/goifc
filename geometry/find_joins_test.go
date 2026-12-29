package geometry

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"
)

func fjWall(id string, a, b [2]float64) PlanWall {
	return PlanWall{ID: id, Edge: [2][2]float64{a, b}, Height: 2.5, Thickness: 0.2, Side: SideLeft}
}

func fjBuild(t *testing.T, walls ...PlanWall) Built {
	t.Helper()
	got, err := BuildPlan(Plan{Walls: walls, FindJoins: true})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func fjCorner() (PlanWall, PlanWall) {
	return fjWall("a", [2]float64{0, 0}, [2]float64{4, 0}), fjWall("b", [2]float64{4, 0.001}, [2]float64{4, 3})
}

func TestFindJoinsCorner(t *testing.T) {
	a, b := fjCorner()
	want := []FoundJoin{{"a", EndB, "b", "start"}, {"b", EndA, "a", "end"}}
	got := fjBuild(t, a, b)
	if !reflect.DeepEqual(got.Joins, want) {
		t.Fatalf("joins = %+v, want %+v", got.Joins, want)
	}
	snapped, _, _, _, _ := findJoins([]PlanWall{a, b})
	if snapped[1].Edge[0] != [2]float64{4, 0} {
		t.Fatalf("b starts at %v, want (4, 0)", snapped[1].Edge[0])
	}
	if b.Edge[0] != [2]float64{4, 0.001} {
		t.Fatal("the caller's wall was changed")
	}
}

func TestFindJoinsStraightRun(t *testing.T) {
	got := fjBuild(t, fjWall("a", [2]float64{0, 0}, [2]float64{4, 0}), fjWall("b", [2]float64{4, 0}, [2]float64{8, 0}))
	if got.Joins != nil {
		t.Fatalf("joins = %+v, want none", got.Joins)
	}
	for _, c := range got.Checks { // only the two free ends
		if c.Kind != CheckOpenEnd || c.At == [2]float64{4, 0} {
			t.Fatalf("check %+v at the run", c)
		}
	}
}

func TestFindJoinsCrowded(t *testing.T) {
	got := fjBuild(t,
		fjWall("a", [2]float64{0, 0}, [2]float64{4, 0}),
		fjWall("b", [2]float64{4, 0}, [2]float64{4, 3}),
		fjWall("c", [2]float64{4, 0}, [2]float64{6, -2}))
	if got.Joins != nil {
		t.Fatalf("joins = %+v, want none", got.Joins)
	}
	var crowded []PlanCheck
	for _, c := range got.Checks {
		if c.Kind == CheckCrowdedCorner {
			crowded = append(crowded, c)
		} else if c.Kind == CheckOverlap { // unjoined bodies at one point do overlap
			continue
		} else if c.Kind != CheckOpenEnd || c.At == [2]float64{4, 0} {
			t.Fatalf("check %+v", c)
		}
	}
	if len(crowded) != 1 || !reflect.DeepEqual(crowded[0].Walls, []string{"a", "b", "c"}) || crowded[0].At != [2]float64{4, 0} || crowded[0].Reason == "" {
		t.Fatalf("crowded checks = %+v", crowded)
	}
}

func TestFindJoinsT(t *testing.T) {
	w := fjWall("w", [2]float64{0, 0}, [2]float64{8, 0})
	w.Side = SideRight // grows to y in [0, 0.2]
	p := fjWall("p", [2]float64{4, 0.2015}, [2]float64{4, 3})
	snapped, corners, _, _, _ := findJoins([]PlanWall{w, p})
	if len(corners) != 0 {
		t.Fatalf("corners = %+v", corners)
	}
	if want := []Join{{End: EndA, Wall: "w"}}; !reflect.DeepEqual(snapped[1].Joins, want) {
		t.Fatalf("joins = %+v, want %+v", snapped[1].Joins, want)
	}
	if got := snapped[1].Edge[0]; math.Abs(got[0]-4) > 1e-12 || math.Abs(got[1]-0.2) > 1e-12 {
		t.Fatalf("p starts at %v, want (4, 0.2)", got)
	}
	got := fjBuild(t, w, p)
	if want := []FoundJoin{{"p", EndA, "w", "path"}}; !reflect.DeepEqual(got.Joins, want) {
		t.Fatalf("joins = %+v, want %+v", got.Joins, want)
	}
}

func TestFindJoinsCornerBeatsT(t *testing.T) {
	a := fjWall("a", [2]float64{0, 0}, [2]float64{4, 0})
	b := fjWall("b", [2]float64{4, -1}, [2]float64{4, 3}) // measured face x = 4 faces a, body at x > 4
	// With b's end far away, a's end B is a T on b's face.
	if got := fjBuild(t, a, b); !reflect.DeepEqual(got.Joins, []FoundJoin{{"a", EndB, "b", "path"}}) {
		t.Fatalf("joins = %+v, want a T; checks %+v", got.Joins, got.Checks)
	}
	// Moved to 1 mm from a's end, along the same face, it is a corner instead.
	b.Edge[0] = [2]float64{4, -0.001}
	_, corners, _, _, _ := findJoins([]PlanWall{a, b})
	if want := []corner{{a: 0, b: 1, endA: EndB, endB: EndA}}; !reflect.DeepEqual(corners, want) {
		t.Fatalf("corners = %+v, want %+v", corners, want)
	}
	got := fjBuild(t, a, b)
	want := []FoundJoin{{"a", EndB, "b", "start"}, {"b", EndA, "a", "end"}}
	if !reflect.DeepEqual(got.Joins, want) {
		t.Fatalf("joins = %+v, want %+v", got.Joins, want)
	}
}

func TestFindJoinsOpenEnd(t *testing.T) {
	got := fjBuild(t, fjWall("a", [2]float64{0, 0}, [2]float64{4, 0}), fjWall("b", [2]float64{4.05, 0}, [2]float64{4.05, 3}))
	if got.Joins != nil || len(got.Checks) != 4 {
		t.Fatalf("joins %+v checks %+v", got.Joins, got.Checks)
	}
	// One check per end, keyed by wall and point, with its gap.
	want := map[string]float64{"a@[0 0]": 0, "a@[4 0]": 0.05, "b@[4.05 0]": 0.05, "b@[4.05 3]": 0}
	seen := map[string]bool{}
	for _, c := range got.Checks {
		if c.Kind != CheckOpenEnd || len(c.Walls) != 1 {
			t.Fatalf("check %+v", c)
		}
		key := fmt.Sprintf("%s@%v", c.Walls[0], c.At)
		gap, ok := want[key]
		if !ok || seen[key] {
			t.Fatalf("check %+v: unexpected or repeated", c)
		}
		seen[key] = true
		if math.Abs(c.Gap-gap) > 1e-12 {
			t.Errorf("%+v: gap, want %v", c, gap)
		}
	}
}

func TestFindJoinsStoreys(t *testing.T) {
	a, b := fjCorner()
	b.Base = 2.5
	got := fjBuild(t, a, b)
	if got.Joins != nil || len(got.Checks) != 4 {
		t.Fatalf("joins %+v checks %+v", got.Joins, got.Checks)
	}
	for _, c := range got.Checks {
		if c.Kind != CheckOpenEnd {
			t.Fatalf("check %+v", c)
		}
	}
}

func TestFindJoinsTinyWall(t *testing.T) {
	a := fjWall("a", [2]float64{0, 0}, [2]float64{4, 0})
	tiny := fjWall("tiny", [2]float64{4, 0}, [2]float64{4, 0.001})
	snapped, corners, _, _, _ := findJoins([]PlanWall{a, tiny})
	if len(corners) != 0 || len(snapped[0].Joins)+len(snapped[1].Joins) != 0 {
		t.Fatalf("corners %+v snapped %+v", corners, snapped)
	}
}

func TestFindJoinsExplicitRefused(t *testing.T) {
	a, b := fjCorner()
	b.Joins = []Join{{End: EndA, Wall: "a"}}
	_, err := BuildPlan(Plan{Walls: []PlanWall{a, b}, FindJoins: true})
	var ie *ItemError
	if !errors.As(err, &ie) || ie.Item != "b" || ie.Err.Error() != "joins are found; do not state them" {
		t.Fatalf("err = %v", err)
	}
}

func TestFindJoinsOff(t *testing.T) {
	a, b := fjCorner()
	got, err := BuildPlan(Plan{Walls: []PlanWall{a, b}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Joins != nil || got.Checks != nil {
		t.Fatalf("joins %+v checks %+v", got.Joins, got.Checks)
	}
	wb, err := BuildWall(b.Edge, b.Base, b.Height, b.Thickness, b.Side, nil)
	if err != nil {
		t.Fatal(err)
	}
	wb.Element.GlobalID = "b"
	if !reflect.DeepEqual(got.Walls[1].Wall, wb) {
		t.Fatal("wall b differs from BuildWall")
	}
}

func TestFindJoinsLoopSnapsBothEnds(t *testing.T) {
	walls := []PlanWall{
		fjWall("a", [2]float64{0, 0}, [2]float64{4, 0}),
		fjWall("b", [2]float64{4, 0.001}, [2]float64{4, 3}),
		fjWall("c", [2]float64{4.001, 3}, [2]float64{0, 3}),
		fjWall("d", [2]float64{0, 3.001}, [2]float64{0, 0.001}),
	}
	snapped, corners, _, _, _ := findJoins(walls)
	if len(corners) != 4 {
		t.Fatalf("corners = %+v", corners)
	}
	if got := snapped[3].Edge; got != [2][2]float64{{0, 3}, {0, 0}} {
		t.Fatalf("d = %v, want (0, 3) to (0, 0)", got)
	}
}

// fjUnjoined returns the unjoined checks of got.
func fjUnjoined(got Built) []PlanCheck {
	var out []PlanCheck
	for _, c := range got.Checks {
		if c.Kind == CheckUnjoined {
			out = append(out, c)
		}
	}
	return out
}

// fjSquare checks that the built wall i of got is w built alone, square.
func fjSquare(t *testing.T, got Built, i int, w PlanWall) {
	t.Helper()
	want, err := BuildWall(w.Edge, w.Base, w.Height, w.Thickness, w.Side, w.Openings)
	if err != nil {
		t.Fatal(err)
	}
	want.Element.GlobalID = w.ID
	if !reflect.DeepEqual(got.Walls[i].Wall, want) {
		t.Fatalf("wall %s is not built square from its drawn edge", w.ID)
	}
}

func TestFoundTMatchesExplicit(t *testing.T) {
	x := PlanWall{ID: "x", Edge: [2][2]float64{{0, 0}, {12, 0}}, Height: 2.5, Thickness: 0.367, Side: SideRight}
	p := fjWall("p", [2]float64{6, 0.367}, [2]float64{6, 5})
	p.Thickness = 0.15
	found := fjBuild(t, x, p)
	p.Joins = []Join{{EndA, "x"}}
	explicit, err := BuildPlan(Plan{Walls: []PlanWall{x, p}})
	if err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		if g, w := found.Walls[i].Wall.Quantities, explicit.Walls[i].Wall.Quantities; g != w {
			t.Fatalf("wall %d: found %+v, explicit %+v", i, g, w)
		}
	}
	if len(fjUnjoined(found)) != 0 {
		t.Fatalf("checks %+v", found.Checks)
	}
}

func TestFoundJoinDoorInCorner(t *testing.T) {
	a, b := cnInward()
	// The door's far side, 3.9, lies past where a's far face ends at the
	// mitre, 3.8.
	a.Openings = []Opening{{Offset: 3, Width: 0.9, Height: 2.1}}
	got := fjBuild(t, a, b)
	c := fjUnjoined(got)
	if len(c) != 1 || c[0].Reason != "opening_in_joint" || !reflect.DeepEqual(c[0].Walls, []string{"a", "b"}) || c[0].At != [2]float64{4, 0} {
		t.Fatalf("unjoined checks %+v", c)
	}
	if got.Joins != nil {
		t.Fatalf("joins %+v", got.Joins)
	}
	fjSquare(t, got, 0, a)
	fjSquare(t, got, 1, b)
}

// fjThrough is a wall along y = 0 whose body lies in y ∈ [0, 0.2].
func fjThrough() PlanWall {
	w := fjWall("w", [2]float64{0, 0}, [2]float64{8, 0})
	w.Side = SideRight
	return w
}

func TestFoundTDoorUnderPartition(t *testing.T) {
	w := fjThrough()
	w.Openings = []Opening{{Offset: 3.9, Width: 0.9, Height: 2.1}}
	p := fjWall("p", [2]float64{4, 0.2015}, [2]float64{4, 3})
	got := fjBuild(t, w, p)
	c := fjUnjoined(got)
	if len(c) != 1 || c[0].Reason != "opening_in_joint" || !reflect.DeepEqual(c[0].Walls, []string{"p", "w"}) {
		t.Fatalf("unjoined checks %+v", c)
	}
	if got.Joins != nil {
		t.Fatalf("joins %+v", got.Joins)
	}
	fjSquare(t, got, 0, w)
	fjSquare(t, got, 1, p)
}

func TestFoundJoinsOverlap(t *testing.T) {
	w := fjThrough()
	p := fjWall("p", [2]float64{4, 0.2}, [2]float64{4, 3})
	q := fjWall("q", [2]float64{4.001, 0.2}, [2]float64{4.001, 3})
	got := fjBuild(t, w, p, q)
	c := fjUnjoined(got)
	if len(c) != 1 || c[0].Reason != "joins_overlap" || !reflect.DeepEqual(c[0].Walls, []string{"q", "w"}) {
		t.Fatalf("unjoined checks %+v", c)
	}
	if want := []FoundJoin{{"p", EndA, "w", "path"}}; !reflect.DeepEqual(got.Joins, want) {
		t.Fatalf("joins %+v, want %+v", got.Joins, want)
	}
	fjSquare(t, got, 2, q)
}

func TestFoundJoinRetryEnds(t *testing.T) {
	walls := []PlanWall{fjThrough()}
	for k := range 20 {
		x := 1 + 0.2*float64(k)
		walls = append(walls, fjWall(string(rune('a'+k)), [2]float64{x, 0.2}, [2]float64{x, 3}))
	}
	got := fjBuild(t, walls...)
	c := fjUnjoined(got)
	if len(c) == 0 || len(got.Joins)+len(c) != 20 {
		t.Fatalf("%d joins, %d unjoined checks, want 20 in all and some refused", len(got.Joins), len(c))
	}
	seen := map[string]bool{}
	for _, j := range got.Joins {
		seen[j.Wall] = true
	}
	for _, x := range c {
		if x.Reason != "joins_overlap" || seen[x.Walls[0]] {
			t.Fatalf("check %+v", x)
		}
		seen[x.Walls[0]] = true
	}
}

// TestFoundTOnMitre: p lands on a's far face where the mitre of the corner
// with b has cut it away, past 3.8.
func TestFoundTOnMitre(t *testing.T) {
	a, b := cnInward()
	p := fjWall("p", [2]float64{3.9, 0.2}, [2]float64{3.9, 2})
	p.Thickness = 0.05
	got := fjBuild(t, a, b, p)
	c := fjUnjoined(got)
	if len(c) != 1 || c[0].Reason != "off_wall" || !reflect.DeepEqual(c[0].Walls, []string{"p", "a"}) {
		t.Fatalf("unjoined checks %+v", c)
	}
	if len(got.Joins) != 2 {
		t.Fatalf("joins %+v, want the corner's two", got.Joins)
	}
	fjSquare(t, got, 2, p)
}

// TestFoundJoinTooShort: b, 0.3 m long, has 0.2 m walls inward at both
// ends, so its two mitres leave its far face no length; the later corner
// goes.
func TestFoundJoinTooShort(t *testing.T) {
	c1 := cnWall("c1", [2]float64{0, 3}, [2]float64{0, 0})
	b := cnWall("b", [2]float64{0, 0}, [2]float64{0.3, 0})
	c2 := cnWall("c2", [2]float64{0.3, 0}, [2]float64{0.3, 3})
	got := fjBuild(t, c1, b, c2)
	c := fjUnjoined(got)
	if len(c) != 1 || c[0].Reason != "too_short" || !reflect.DeepEqual(c[0].Walls, []string{"b", "c2"}) || c[0].At != [2]float64{0.3, 0} {
		t.Fatalf("unjoined checks %+v", c)
	}
	if want := []FoundJoin{{"c1", EndB, "b", "start"}, {"b", EndA, "c1", "end"}}; !reflect.DeepEqual(got.Joins, want) {
		t.Fatalf("joins %+v, want %+v", got.Joins, want)
	}
	fjSquare(t, got, 2, c2)
}

// TestFoundJoinSnapPushesDoorOut: p builds alone, but snapping its start
// 1.5 mm onto w's face leaves its door, which keeps its place, 0.3 mm
// before the new start.
func TestFoundJoinSnapPushesDoorOut(t *testing.T) {
	w := fjThrough()
	p := fjWall("p", [2]float64{4, 0.1985}, [2]float64{4, 3})
	p.Openings = []Opening{{Offset: 0.0012, Width: 0.9, Height: 2.1}}
	got := fjBuild(t, w, p)
	c := fjUnjoined(got)
	if len(c) != 1 || c[0].Reason != "opening_in_joint" || !reflect.DeepEqual(c[0].Walls, []string{"p", "w"}) {
		t.Fatalf("unjoined checks %+v", c)
	}
	if got.Joins != nil {
		t.Fatalf("joins %+v", got.Joins)
	}
	fjSquare(t, got, 1, p)
}

// TestFoundTTrimPushesDoorOut: p's far end lies 1.5 mm past v's face, so
// the T trim leaves its door 1.5 mm short of that end. Only that join goes.
func TestFoundTTrimPushesDoorOut(t *testing.T) {
	w := fjThrough()
	v := fjWall("v", [2]float64{0, 3}, [2]float64{8, 3}) // body in y ∈ [2.8, 3]
	p := fjWall("p", [2]float64{4, 0.2}, [2]float64{4, 2.8015})
	p.Openings = []Opening{{Offset: 1.7, Width: 0.9, Height: 2.1}}
	got := fjBuild(t, w, v, p)
	c := fjUnjoined(got)
	if len(c) != 1 || c[0].Reason != "opening_in_joint" || !reflect.DeepEqual(c[0].Walls, []string{"p", "v"}) {
		t.Fatalf("unjoined checks %+v", c)
	}
	if want := []FoundJoin{{"p", EndA, "w", "path"}}; !reflect.DeepEqual(got.Joins, want) {
		t.Fatalf("joins %+v, want %+v", got.Joins, want)
	}
	if l := got.Walls[2].Wall.Quantities.Length; math.Abs(l-2.6015) > 1e-9 {
		t.Fatalf("p's length %v, want its drawn 2.6015", l)
	}
}

func TestFoundJoinsTooMany(t *testing.T) {
	w := fjThrough()
	w.Edge[1] = [2]float64{400, 0}
	walls := []PlanWall{w}
	for k := range 300 {
		x := 1 + 1.3*float64(k)
		walls = append(walls, fjWall(fmt.Sprintf("p%d", k), [2]float64{x, 0.2}, [2]float64{x, 3}))
	}
	got := fjBuild(t, walls...)
	if len(got.Joins) != maxOpenings || got.Joins[maxOpenings-1].Wall != fmt.Sprintf("p%d", maxOpenings-1) {
		t.Fatalf("%d joins, want the first %d", len(got.Joins), maxOpenings)
	}
	c := fjUnjoined(got)
	if len(c) != 300-maxOpenings {
		t.Fatalf("%d unjoined checks, want %d", len(c), 300-maxOpenings)
	}
	for k, x := range c {
		if x.Reason != "too_many_joins" || x.Walls[0] != fmt.Sprintf("p%d", maxOpenings+k) {
			t.Fatalf("check %+v", x)
		}
	}
}

// fjSplitRun is an outer run split at x = 6 into a and b, 0.367 thick with
// the body toward +y, and a partition p 0.15 thick from (6, 0) to far.
func fjSplitRun(far [2]float64) (PlanWall, PlanWall, PlanWall) {
	a := PlanWall{ID: "a", Edge: [2][2]float64{{0, 0}, {6, 0}}, Height: 2.5, Thickness: 0.367, Side: SideRight}
	b := PlanWall{ID: "b", Edge: [2][2]float64{{6, 0}, {12, 0}}, Height: 2.5, Thickness: 0.367, Side: SideRight}
	p := fjWall("p", [2]float64{6, 0}, far)
	p.Thickness = 0.15
	return a, b, p
}

// fjSplitRunJoined checks that p is the only join, at path to want, that
// a and b lose aPart and bPart metres of strip, and that nothing overlaps or
// crowds.
func fjSplitRunJoined(t *testing.T, got Built, want string, aPart, bPart float64) {
	t.Helper()
	if w := []FoundJoin{{"p", EndA, want, "path"}}; !reflect.DeepEqual(got.Joins, w) {
		t.Fatalf("joins = %+v, want %+v", got.Joins, w)
	}
	for _, c := range got.Checks {
		if c.Kind != CheckOpenEnd {
			t.Fatalf("check %+v", c)
		}
	}
	for i, part := range []float64{aPart, bPart} {
		q := got.Walls[i].Wall.Quantities
		if math.Abs(q.OtherJoins-part*2.5) > 1e-9 || q.MeasuredJoins != 0 {
			t.Errorf("%s: joins %v / %v, want other %v", got.Walls[i].ID, q.MeasuredJoins, q.OtherJoins, part*2.5)
		}
	}
}

func TestFindJoinsSplitRunT(t *testing.T) {
	a, b, p := fjSplitRun([2]float64{6, 5}) // p grows to x in [6, 6.15]: on b, flush with the seam
	snapped, corners, _, _, _ := findJoins([]PlanWall{a, b, p})
	if len(corners) != 0 || snapped[0].Joins != nil || snapped[1].Joins != nil {
		t.Fatalf("corners %+v, a and b joins %+v %+v", corners, snapped[0].Joins, snapped[1].Joins)
	}
	if want := []Join{{End: EndA, Wall: "b"}}; !reflect.DeepEqual(snapped[2].Joins, want) {
		t.Fatalf("p joins = %+v, want %+v", snapped[2].Joins, want)
	}
	if got := snapped[2].Edge[0]; math.Abs(got[0]-6) > 1e-12 || math.Abs(got[1]-0.367) > 1e-12 {
		t.Fatalf("p starts at %v, want (6, 0.367)", got)
	}
	fjSplitRunJoined(t, fjBuild(t, a, b, p), "b", 0, 0.15)

	p.Side = SideRight // grows to x in [5.85, 6]: on a
	fjSplitRunJoined(t, fjBuild(t, a, b, p), "a", 0.15, 0)
}

func TestFindJoinsSplitRunTOffSeam(t *testing.T) {
	// p leans to -x; at the run face y = 0.367 its strip runs from x =
	// 6 - 0.2·0.367/5 to there plus 0.15/cos, across the seam, mostly on b.
	a, b, p := fjSplitRun([2]float64{5.8, 5})
	lo := 6 - 0.2*0.367/5
	hi := lo + 0.15*math.Hypot(0.2, 5)/5
	fjSplitRunJoined(t, fjBuild(t, a, b, p), "b", 6-lo, hi-6)

	a, b, p = fjSplitRun([2]float64{6.2, 5}) // leans to +x
	p.Side = SideRight                       // so the strip runs from 6.0147 back across the seam, mostly on a
	hi = 6 + 0.2*0.367/5
	lo = hi - 0.15*math.Hypot(0.2, 5)/5
	fjSplitRunJoined(t, fjBuild(t, a, b, p), "a", 6-lo, hi-6)
}

func TestFindJoinsSplitRunTDoorAtSeam(t *testing.T) {
	door := func(at float64) []Opening { return []Opening{{Offset: at, Width: 0.9, Height: 2.1}} }
	for name, tc := range map[string]struct {
		far      [2]float64
		onA, onB []Opening
		walls    []string // p, the through wall, and the door's wall if another
	}{
		"door on b under the strip":        {far: [2]float64{6, 5}, onB: door(0.05), walls: []string{"p", "b"}},
		"door on a under the partner part": {far: [2]float64{5.8, 5}, onA: door(5.09), walls: []string{"p", "b", "a"}},
	} {
		t.Run(name, func(t *testing.T) {
			a, b, p := fjSplitRun(tc.far)
			a.Openings, b.Openings = tc.onA, tc.onB
			got := fjBuild(t, a, b, p)
			c := fjUnjoined(got)
			if len(c) != 1 || c[0].Reason != "opening_in_joint" || !reflect.DeepEqual(c[0].Walls, tc.walls) {
				t.Fatalf("unjoined checks %+v", c)
			}
			if got.Joins != nil {
				t.Fatalf("joins %+v", got.Joins)
			}
			fjSquare(t, got, 2, p)
		})
	}
}

func TestFindJoinsSplitRunTRotated(t *testing.T) {
	// TestFindJoinsSplitRunT's shape turned 23° about the origin, every
	// coordinate rounded to 1 mm: a and b are then 1.5e-4 rad out of line.
	// (At 30° the rounding happens to keep them in line.)
	sin, cos := math.Sincos(23 * math.Pi / 180)
	turn := func(q [2]float64) [2]float64 {
		return [2]float64{math.Round((q[0]*cos-q[1]*sin)*1000) / 1000, math.Round((q[0]*sin+q[1]*cos)*1000) / 1000}
	}
	a, b, p := fjSplitRun([2]float64{6, 5})
	for _, w := range []*PlanWall{&a, &b, &p} {
		w.Edge = [2][2]float64{turn(w.Edge[0]), turn(w.Edge[1])}
	}
	got := fjBuild(t, a, b, p)
	if w := []FoundJoin{{"p", EndA, "b", "path"}}; !reflect.DeepEqual(got.Joins, w) {
		t.Fatalf("joins = %+v, want %+v; checks %+v", got.Joins, w, got.Checks)
	}
	for _, c := range got.Checks {
		if c.Kind != CheckOpenEnd {
			t.Fatalf("check %+v", c)
		}
	}
}

func TestFindJoinsFourWay(t *testing.T) {
	got := fjBuild(t,
		fjWall("a", [2]float64{0, 0}, [2]float64{4, 0}),
		fjWall("b", [2]float64{4, 0}, [2]float64{8, 0}),
		fjWall("c", [2]float64{4, 0}, [2]float64{4, 3}),
		fjWall("d", [2]float64{4, 0}, [2]float64{4, -3}))
	fjCrowdedOnly(t, got, []string{"a", "b", "c", "d"})
}

func TestFindJoinsThreeNoRun(t *testing.T) {
	got := fjBuild(t,
		fjWall("a", [2]float64{0, 0}, [2]float64{4, 0}),
		fjWall("b", [2]float64{4, 0}, [2]float64{7, 2}),
		fjWall("c", [2]float64{4, 0}, [2]float64{4, -3}))
	fjCrowdedOnly(t, got, []string{"a", "b", "c"})
}

// fjCrowdedOnly checks that got has no joins and one crowded_corner at
// (4, 0) naming walls.
func fjCrowdedOnly(t *testing.T, got Built, walls []string) {
	t.Helper()
	if got.Joins != nil {
		t.Fatalf("joins = %+v, want none", got.Joins)
	}
	var crowded []PlanCheck
	for _, c := range got.Checks {
		if c.Kind == CheckCrowdedCorner {
			crowded = append(crowded, c)
		}
	}
	if len(crowded) != 1 || !reflect.DeepEqual(crowded[0].Walls, walls) || crowded[0].At != [2]float64{4, 0} {
		t.Fatalf("crowded checks = %+v", crowded)
	}
}

func TestFindJoinsRunTKeepsOpenings(t *testing.T) {
	// An 8 × 6 ring measured on its outer faces, 0.3 m thick inward, its
	// bottom drawn in two pieces. p is drawn from the outer face, so its end
	// is trimmed 0.3 m to the run's inner face; its door stays at y 1.0–1.8.
	ring := []PlanWall{
		fjWall("b1", [2]float64{0, 0}, [2]float64{4, 0}),
		fjWall("b2", [2]float64{4, 0}, [2]float64{8, 0}),
		fjWall("r", [2]float64{8, 0}, [2]float64{8, 6}),
		fjWall("t", [2]float64{8, 6}, [2]float64{0, 6}),
		fjWall("l", [2]float64{0, 6}, [2]float64{0, 0}),
	}
	for i := range ring {
		ring[i].Side, ring[i].Thickness = SideRight, 0.3
	}
	p := fjWall("p", [2]float64{4, 0}, [2]float64{4, 5.7})
	p.Openings = []Opening{{Offset: 1, Width: 0.8, Height: 2.1}}
	got := fjBuild(t, append(ring, p)...)
	if len(got.Checks) != 0 || len(got.Spaces) != 2 {
		t.Fatalf("checks %+v spaces %+v", got.Checks, got.Spaces)
	}
	for _, b := range got.Walls {
		if b.ID != "p" {
			continue
		}
		m := b.Wall.Measured
		if len(m.Openings) != 1 {
			t.Fatalf("openings %+v", m.Openings)
		}
		o := m.Openings[0]
		from, to := m.Origin[1]+m.U[1]*o.Offset, m.Origin[1]+m.U[1]*(o.Offset+o.Width)
		if math.Abs(m.Origin[1]-0.3) > 1e-9 || math.Abs(from-1) > 1e-9 || math.Abs(to-1.8) > 1e-9 {
			t.Fatalf("p starts at y %v, door at y %v–%v; want 0.3, 1.0–1.8", m.Origin[1], from, to)
		}
		return
	}
	t.Fatal("no wall p")
}

// TestFindJoinsTMovesAtMostTol: a partition at 30° to a face whose end is
// 6 mm from it would move 12 mm along its axis to reach the face. An end
// moves by at most the 1 cm tolerance, so it stays an open end.
func TestFindJoinsTMovesAtMostTol(t *testing.T) {
	w := fjWall("w", [2]float64{0, 0}, [2]float64{8, 0})
	w.Side = SideRight // grows to y in [0, 0.2]
	c, s := math.Cos(math.Pi/6), math.Sin(math.Pi/6)
	p := fjWall("p", [2]float64{4, 0.206}, [2]float64{4 + 3*c, 0.206 + 3*s})
	got := fjBuild(t, w, p)
	if got.Joins != nil {
		t.Fatalf("joins = %+v, want none", got.Joins)
	}
	open := false
	for _, ch := range got.Checks {
		if ch.Kind == CheckOpenEnd && ch.Walls[0] == "p" && ch.At == p.Edge[0] {
			open = true
		}
	}
	if !open {
		t.Fatalf("checks %+v, want an open end at p's start", got.Checks)
	}
	p.Edge[0] = [2]float64{4, 0.2045} // 9 mm along the axis: joins
	if got := fjBuild(t, w, p); len(got.Joins) != 1 {
		t.Fatalf("joins = %+v, want one T", got.Joins)
	}
}

// TestFindJoinsRunTNeedsOneCluster: four ends on an 8 mm square. Each end is
// within 1 cm of its two neighbours but not of the end across the diagonal,
// so no three of them are one point. No end may be given a run role twice.
func TestFindJoinsRunTNeedsOneCluster(t *testing.T) {
	const d = 0.008
	walls := []PlanWall{
		fjWall("a", [2]float64{0, 0}, [2]float64{4, 0}),
		fjWall("b", [2]float64{4 + d, 0}, [2]float64{8, 0}),
		fjWall("c", [2]float64{4 + d, d}, [2]float64{4 + d, 3}),
		fjWall("d", [2]float64{4, d}, [2]float64{1, 3}),
	}
	_, corners, _, _, runs := findJoins(walls)
	if len(runs) != 0 || len(corners) != 0 {
		t.Fatalf("runs %v corners %+v, want none", runs, corners)
	}
	got := fjBuild(t, walls...)
	if got.Joins != nil {
		t.Fatalf("joins = %+v, want none", got.Joins)
	}
}

// TestFoundCornerMeshCapIsUnjoined: a fits the mesh cap exactly as drawn,
// but its mitre adds a grid column at the far face's new end, which passes
// the cap. The corner is refused as an unjoined check, both walls stay
// square, and the plan still builds.
func TestFoundCornerMeshCapIsUnjoined(t *testing.T) {
	a := cnWall("a", [2]float64{0, 0}, [2]float64{8.8, 0})
	b := cnWall("b", [2]float64{8.8, 0.001}, [2]float64{8.8, 3})
	a.Thickness, a.Layers = 0, []float64{0.1, 0.1}
	for k := range 255 {
		a.Openings = append(a.Openings, Opening{Offset: 0.01 + float64(k)*0.03, Width: 0.01, Sill: float64(k) * 0.008, Height: 0.004})
	}
	a.Openings = append(a.Openings, Opening{Offset: 0.04, Width: 0.01, Sill: 254*0.008 + 0.004, Height: 0.1})
	span := wallSpan{8.8, 0, 8.8}
	if c := layerCells(splitLayers(span, a.Layers, a.Openings), a.Height); c != maxMeshCells {
		t.Fatalf("drawn cells %d, want the cap %d", c, maxMeshCells)
	}
	got := fjBuild(t, a, b)
	if got.Joins != nil {
		t.Fatalf("joins = %+v, want none", got.Joins)
	}
	if c := cnUnjoined(t, got); c.Reason != "too_much_mesh" || !reflect.DeepEqual(c.Walls, []string{"a", "b"}) {
		t.Fatalf("check %+v", c)
	}
}

// TestFoundTAfterRestoredWall: b's start is pulled 7.5 mm into line with a.
// Its door keeps its place and then lies under 1 mm from b's new start, so b
// is built as drawn. p's T on b was trimmed against b's pulled face, and
// must be trimmed again against the face b is built with, where it does not
// land: an unjoined check, not a join listed against a face that is not
// there.
func TestFoundTAfterRestoredWall(t *testing.T) {
	a := PlanWall{ID: "a", Edge: [2][2]float64{{0, 0}, {4, 0}}, Side: SideRight, Thickness: 0.2, Height: 2.5}
	b := PlanWall{ID: "b", Edge: [2][2]float64{{4, 0.0075}, {5, 0}}, Side: SideRight, Thickness: 0.2, Height: 2.5,
		Openings: []Opening{{Offset: 0.00103, Width: 0.005, Height: 0.5}}}
	p := PlanWall{ID: "p", Edge: [2][2]float64{{4.0055, 0.2}, {4.0055, 2}}, Side: SideLeft, Thickness: 0.0055, Base: 1.5, Height: 1}
	got := fjBuild(t, a, b, p)
	if got.Joins != nil {
		t.Fatalf("joins = %+v, want none", got.Joins)
	}
	found := false
	for _, c := range fjUnjoined(got) {
		if reflect.DeepEqual(c.Walls, []string{"p", "b"}) && c.Reason == "not_on_face" {
			found = true
		}
	}
	if !found {
		t.Fatalf("unjoined %+v, want p on b not_on_face", fjUnjoined(got))
	}
}

func fjFace() PlanWall {
	w := fjWall("w", [2]float64{0, 0}, [2]float64{8, 0})
	w.Side = SideRight // grows to y in [0, 0.2]
	return w
}

func TestFindJoinsTWithin1cm(t *testing.T) {
	for _, gap := range []float64{0.003, 0.009} {
		w := fjFace()
		p := fjWall("p", [2]float64{4, 0.2 + gap}, [2]float64{4, 3})
		if want := []FoundJoin{{"p", EndA, "w", "path"}}; !reflect.DeepEqual(fjBuild(t, w, p).Joins, want) {
			t.Fatalf("gap %v: joins = %+v, want %+v", gap, fjBuild(t, w, p).Joins, want)
		}
		snapped, _, _, _, _ := findJoins([]PlanWall{w, p})
		if got := snapped[1].Edge[0]; math.Abs(got[0]-4) > 1e-12 || math.Abs(got[1]-0.2) > 1e-12 {
			t.Fatalf("gap %v: p starts at %v, want (4, 0.2)", gap, got)
		}
	}
}

func TestFindJoinsOpenEndOver1cm(t *testing.T) {
	p := fjWall("p", [2]float64{4, 0.211}, [2]float64{4, 3})
	got := fjBuild(t, fjFace(), p)
	if got.Joins != nil {
		t.Fatalf("joins = %+v, want none", got.Joins)
	}
	for _, c := range got.Checks {
		if c.Kind == CheckOpenEnd && c.Walls[0] == "p" && c.At == p.Edge[0] {
			if math.Abs(c.Gap-0.011) > 1e-9 {
				t.Fatalf("gap %v, want 0.011", c.Gap)
			}
			return
		}
	}
	t.Fatalf("checks %+v, want an open end at p's start", got.Checks)
}

func TestFindJoinsCornerWithin1cm(t *testing.T) {
	a := fjWall("a", [2]float64{0, 0}, [2]float64{4, 0})
	b := fjWall("b", [2]float64{4, 0.005}, [2]float64{4, 3})
	want := []FoundJoin{{"a", EndB, "b", "start"}, {"b", EndA, "a", "end"}}
	if got := fjBuild(t, a, b); !reflect.DeepEqual(got.Joins, want) {
		t.Fatalf("joins = %+v, want %+v", got.Joins, want)
	}
}

// TestFindJoinsShortWallCrowded: a 5 mm wall has both ends within 1 cm of
// its neighbours' ends, so the corner is ambiguous and is reported.
func TestFindJoinsShortWallCrowded(t *testing.T) {
	got := fjBuild(t,
		fjWall("a", [2]float64{0, 0}, [2]float64{4, 0}),
		fjWall("s", [2]float64{4, 0}, [2]float64{4, 0.005}),
		fjWall("c", [2]float64{4, 0.005}, [2]float64{8, 0.005}))
	if got.Joins != nil {
		t.Fatalf("joins = %+v, want none", got.Joins)
	}
	for _, c := range got.Checks {
		if c.Kind == CheckCrowdedCorner && slices.Contains(c.Walls, "s") {
			return
		}
	}
	t.Fatalf("checks %+v, want a crowded_corner naming s", got.Checks)
}

// fjDoorAt is where wall id's first opening runs along axis k of the plan.
func fjDoorAt(t *testing.T, got Built, id string, k int) (from, to float64) {
	t.Helper()
	for _, b := range got.Walls {
		if b.ID == id {
			m := b.Wall.Measured
			if len(m.Openings) != 1 {
				t.Fatalf("%s openings %+v", id, m.Openings)
			}
			o := m.Openings[0]
			return m.Origin[k] + m.U[k]*o.Offset, m.Origin[k] + m.U[k]*(o.Offset+o.Width)
		}
	}
	t.Fatalf("no wall %s", id)
	return 0, 0
}

// TestFindJoinsCornerKeepsOpenings: b's start snaps 8 mm onto a's end; its
// door stays where it was drawn.
func TestFindJoinsCornerKeepsOpenings(t *testing.T) {
	a := fjWall("a", [2]float64{0, 0}, [2]float64{4, 0})
	b := fjWall("b", [2]float64{4, 0.008}, [2]float64{4, 3})
	b.Openings = []Opening{{Offset: 1, Width: 0.9, Height: 2.1}}
	got := fjBuild(t, a, b)
	if len(got.Joins) != 2 {
		t.Fatalf("joins = %+v, want the corner", got.Joins)
	}
	if from, to := fjDoorAt(t, got, "b", 1); math.Abs(from-1.008) > 1e-9 || math.Abs(to-1.908) > 1e-9 {
		t.Fatalf("door at y %v–%v, want 1.008–1.908", from, to)
	}
}

// TestFindJoinsRunWithGapFindsRoom: the room's bottom is drawn in two pieces
// 5 mm apart, in line. The run closes and the room is found.
func TestFindJoinsRunWithGapFindsRoom(t *testing.T) {
	walls := []PlanWall{
		fjWall("b1", [2]float64{0, 0}, [2]float64{3, 0}),
		fjWall("b2", [2]float64{3.005, 0}, [2]float64{6, 0}),
		fjWall("r", [2]float64{6, 0}, [2]float64{6, 4}),
		fjWall("t", [2]float64{6, 4}, [2]float64{0, 4}),
		fjWall("l", [2]float64{0, 4}, [2]float64{0, 0}),
	}
	for i := range walls {
		walls[i].Side = SideRight
	}
	got := fjBuild(t, walls...)
	if len(got.Checks) != 0 || len(got.Spaces) != 1 {
		t.Fatalf("checks %+v spaces %+v", got.Checks, got.Spaces)
	}
}

// TestFindJoinsRunWeldUnjoinedIsReported: b2 overlaps b1 by 5 mm in line.
// Pulling b2's start onto b1's end leaves its door before the new start, so
// b2 is built as drawn. The run is reported as unjoined; b2's corner with r
// stays.
func TestFindJoinsRunWeldUnjoinedIsReported(t *testing.T) {
	b2 := fjWall("b2", [2]float64{2.995, 0}, [2]float64{6, 0})
	b2.Openings = []Opening{{Offset: 0.002, Width: 0.9, Height: 2.1}}
	walls := []PlanWall{
		fjWall("b1", [2]float64{0, 0}, [2]float64{3, 0}),
		b2,
		fjWall("r", [2]float64{6, 0}, [2]float64{6, 4}),
		fjWall("t", [2]float64{6, 4}, [2]float64{0, 4}),
		fjWall("l", [2]float64{0, 4}, [2]float64{0, 0}),
	}
	for i := range walls {
		walls[i].Side = SideRight
	}
	got := fjBuild(t, walls...)
	c := fjUnjoined(got)
	if len(c) != 1 || c[0].Reason != "opening_in_joint" || !reflect.DeepEqual(c[0].Walls, []string{"b2", "b1"}) || c[0].At != [2]float64{3, 0} {
		t.Fatalf("unjoined checks %+v, want one for b2 and b1 at (3, 0)", c)
	}
	if !slices.Contains(got.Joins, FoundJoin{"b2", EndB, "r", "start"}) {
		t.Fatalf("joins %+v, want b2's corner with r", got.Joins)
	}
}

// TestFindJoinsRefusedRunFindsRoom: b's run onto a is refused because its
// door would fall before its new start. b is built as drawn and leaves the
// room a, r, t and l bound alone.
func TestFindJoinsRefusedRunFindsRoom(t *testing.T) {
	b := fjWall("b", [2]float64{5.995, 0}, [2]float64{9, 0})
	b.Openings = []Opening{{Offset: 0.002, Width: 0.9, Height: 2.1}}
	walls := []PlanWall{
		fjWall("a", [2]float64{0, 0}, [2]float64{6, 0}),
		fjWall("r", [2]float64{4, 0.2}, [2]float64{4, 4}),
		fjWall("t", [2]float64{4, 4}, [2]float64{0, 4}),
		fjWall("l", [2]float64{0, 4}, [2]float64{0, 0}),
		b,
	}
	for i := range walls {
		walls[i].Side = SideRight
	}
	got := fjBuild(t, walls...)
	if len(got.Spaces) != 1 {
		t.Fatalf("spaces %+v checks %+v, want one room", got.Spaces, got.Checks)
	}
}

// TestFindJoinsRunTAfterRefusedCorner: a, b and p meet within 1 cm, a and
// b in line. p's far end would weld onto d, which turns p past
// minJoinAngle, so that corner is refused as too_short; p's T onto the run
// stands, and no crowded check names walls the run pulled together.
func TestFindJoinsRunTAfterRefusedCorner(t *testing.T) {
	thin := func(w PlanWall) PlanWall { w.Thickness = 0.002; return w }
	walls := []PlanWall{
		thin(fjWall("a", [2]float64{0, 0}, [2]float64{4, 0})),
		thin(fjWall("b", [2]float64{4.005, 0}, [2]float64{8, 0})),
		thin(fjWall("d", [2]float64{4.03, 0}, [2]float64{4.03, -2})),
		thin(fjWall("p", [2]float64{4.002, 0}, [2]float64{4.026031542398457, 0.006890933895425})),
	}
	snapped, corners, checks, _, runs := findJoins(walls)
	if !reflect.DeepEqual(runs, [][2]int{{0, 1}}) || len(corners) != 0 || len(snapped[3].Joins) != 1 {
		t.Fatalf("runs %v corners %+v p joins %+v", runs, corners, snapped[3].Joins)
	}
	for _, c := range checks {
		if c.Kind == CheckCrowdedCorner || c.Kind == CheckUnjoined && (c.Reason != "too_short" || !reflect.DeepEqual(c.Walls, []string{"d", "p"})) {
			t.Fatalf("check %+v", c)
		}
	}
}

// TestFindJoinsWeldKeepsDirection: s is 12 mm long, and welds at both ends
// would turn it about 49°. A weld may not turn a wall that far.
func TestFindJoinsWeldKeepsDirection(t *testing.T) {
	walls := []PlanWall{
		fjWall("a", [2]float64{-1, -0.008}, [2]float64{0.005, -0.008}),
		fjWall("s", [2]float64{0, 0}, [2]float64{0.012, 0}),
		fjWall("b", [2]float64{0.007, 0.008}, [2]float64{1, 0.008}),
	}
	snapped, _, _, _, _ := findJoins(walls)
	d := snapped[1].Edge
	if math.Abs(math.Atan2(d[1][1]-d[0][1], d[1][0]-d[0][0])) > minJoinAngle {
		t.Fatalf("s turned to %v", d)
	}
}
