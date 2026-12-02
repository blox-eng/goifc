package geometry

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"testing"
	"time"
)

func ovChecks(got Built) []PlanCheck {
	var out []PlanCheck
	for _, c := range got.Checks {
		if c.Kind == CheckOverlap {
			out = append(out, c)
		}
	}
	return out
}

func ovCross() (PlanWall, PlanWall) {
	return fjWall("a", [2]float64{-2, 0}, [2]float64{2, 0}), fjWall("b", [2]float64{0, -2}, [2]float64{0, 2})
}

func TestOverlapCrossing(t *testing.T) {
	a, b := ovCross()
	got := ovChecks(fjBuild(t, a, b))
	if len(got) != 1 || len(got[0].Walls) != 2 || got[0].Walls[0] != "a" || got[0].Walls[1] != "b" {
		t.Fatalf("checks %+v", got)
	}
	// a's body grows to -y, b's to +x: the overlap is the 0.2 m square
	// [0,0.2] x [-0.2,0].
	if at := got[0].At; math.Abs(at[0]-0.1) > 1e-9 || math.Abs(at[1]+0.1) > 1e-9 {
		t.Fatalf("At %v, want (0.1, -0.1)", at)
	}
}

func TestOverlapJoinedNone(t *testing.T) {
	a, b := cnInward()
	if got := ovChecks(fjBuild(t, a, b)); got != nil {
		t.Fatalf("checks %+v", got)
	}
}

func TestOverlapStoreys(t *testing.T) {
	a, b := ovCross()
	b.Base = 2.5
	if got := ovChecks(fjBuild(t, a, b)); got != nil {
		t.Fatalf("checks %+v", got)
	}
}

func TestOverlapManyWalls(t *testing.T) {
	var walls []PlanWall
	for r := 0; r < 20; r++ {
		for c := 0; c < 25; c++ {
			x, y := float64(c)*5, float64(r)*5
			ring := [][2]float64{{x, y}, {x + 4, y}, {x + 4, y + 4}, {x, y + 4}}
			for k := range ring {
				id := fmt.Sprintf("r%d_%d_%d", r, c, k)
				walls = append(walls, fjWall(id, ring[k], ring[(k+1)%4]))
			}
		}
	}
	for k := 0; k < 4; k++ { // loose crossings far from the rooms
		x := 500 + float64(k)*10
		walls = append(walls,
			fjWall(fmt.Sprintf("xa%d", k), [2]float64{x - 2, 0}, [2]float64{x + 2, 0}),
			fjWall(fmt.Sprintf("xb%d", k), [2]float64{x, -2}, [2]float64{x, 2}))
	}
	start := time.Now()
	got, err := BuildPlan(Plan{Walls: walls, FindJoins: true})
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("built %d walls in %v", len(walls), d)
	}
	if len(got.Joins) != 2*(len(walls)-8) {
		t.Fatalf("%d joins for %d walls", len(got.Joins), len(walls))
	}
	c := ovChecks(got)
	if len(c) != 4 {
		t.Fatalf("%d overlaps, want the 4 crossings: %+v", len(c), c)
	}
	for k, o := range c {
		if want := []string{fmt.Sprintf("xa%d", k), fmt.Sprintf("xb%d", k)}; o.Walls[0] != want[0] || o.Walls[1] != want[1] {
			t.Fatalf("overlap %d is %v, want %v", k, o.Walls, want)
		}
	}
}

func TestOverlapManyPartners(t *testing.T) {
	// w starts after its partners (they sort first) but has the lowest index.
	walls := []PlanWall{fjWall("w", [2]float64{5.1, 0}, [2]float64{9, 0})}
	for k := 1; k <= 3; k++ {
		x := 4.94 + float64(k)*0.01
		walls = append(walls, fjWall(fmt.Sprintf("p%d", k), [2]float64{x, -2}, [2]float64{x, 2}))
	}
	got := ovChecks(fjBuild(t, walls...))
	seen := map[string]bool{}
	for _, c := range got {
		seen[c.Walls[0]+","+c.Walls[1]] = true
	}
	for _, want := range []string{"w,p1", "w,p2", "w,p3"} {
		if !seen[want] {
			t.Errorf("missing %s in %+v", want, got)
		}
	}
}

// spBox is four walls whose inside face is 4 × 3, bodies outward, numbered
// from id.
func spBox(id string, base float64) []PlanWall {
	ring := [][2]float64{{0, 0}, {4, 0}, {4, 3}, {0, 3}}
	var walls []PlanWall
	for k := range ring {
		w := fjWall(fmt.Sprintf("%s%d", id, k+1), ring[k], ring[(k+1)%4])
		w.Base = base
		walls = append(walls, w)
	}
	return walls
}

func spNear(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func spChecks(got Built, kind string) []PlanCheck {
	var out []PlanCheck
	for _, c := range got.Checks {
		if c.Kind == kind {
			out = append(out, c)
		}
	}
	return out
}

func TestSpacesBox(t *testing.T) {
	walls := spBox("w", 0)
	got := fjBuild(t, walls...)
	if len(got.Spaces) != 1 {
		t.Fatalf("spaces %+v", got.Spaces)
	}
	s := got.Spaces[0]
	if s.ID != "s1" || !reflect.DeepEqual(s.Walls, []string{"w1", "w2", "w3", "w4"}) {
		t.Fatalf("space %+v", s)
	}
	want := [][2]float64{{0, 0}, {4, 0}, {4, 3}, {0, 3}}
	if len(s.Outline) != len(want) {
		t.Fatalf("outline %v, want %v", s.Outline, want)
	}
	for i, p := range want {
		if math.Hypot(s.Outline[i][0]-p[0], s.Outline[i][1]-p[1]) > 1e-9 {
			t.Fatalf("outline %v, want %v", s.Outline, want)
		}
	}
	spNear(t, "Area", s.Quantities.Area, 12)
	spNear(t, "Perimeter", s.Quantities.Perimeter, 14)
	spNear(t, "NetPerimeter", s.Quantities.NetPerimeter, 14)
	spNear(t, "Volume", s.Quantities.Volume, 30)

	walls[0].Openings = []Opening{{Offset: 1, Width: 0.9, Height: 2.1}}
	walls[1].Openings = []Opening{{Offset: 1, Sill: 0.9, Width: 1.2, Height: 1.2}}
	got = fjBuild(t, walls...)
	if len(got.Spaces) != 1 {
		t.Fatalf("spaces %+v", got.Spaces)
	}
	spNear(t, "NetPerimeter with a door", got.Spaces[0].Quantities.NetPerimeter, 13.1)
}

func TestSpacesGap(t *testing.T) {
	walls := spBox("w", 0)
	walls[3].Edge[1] = [2]float64{0, 0.05}
	got := fjBuild(t, walls...)
	if got.Spaces != nil {
		t.Fatalf("spaces %+v", got.Spaces)
	}
	open := spChecks(got, CheckOpenEnd)
	if len(open) != 2 {
		t.Fatalf("open ends %+v", open)
	}
	for _, c := range open {
		if c.Walls[0] != "w1" && c.Walls[0] != "w4" {
			t.Errorf("open end %+v", c)
		}
		spNear(t, "Gap", c.Gap, 0.05)
	}
}

func TestSpacesSplit(t *testing.T) {
	walls := append(spBox("w", 0), fjWall("p", [2]float64{2, 0}, [2]float64{2, 3}))
	got := fjBuild(t, walls...)
	if len(got.Spaces) != 2 {
		t.Fatalf("spaces %+v", got.Spaces)
	}
	// p's body grows to +x: [2, 2.2].
	s1, s2 := got.Spaces[0], got.Spaces[1]
	if s1.ID != "s1" || s2.ID != "s2" {
		t.Fatalf("spaces %+v", got.Spaces)
	}
	spNear(t, "s1 Area", s1.Quantities.Area, 6)
	spNear(t, "s2 Area", s2.Quantities.Area, 1.8*3)
	if !reflect.DeepEqual(s1.Walls, []string{"w1", "p", "w3", "w4"}) || !reflect.DeepEqual(s2.Walls, []string{"w1", "w2", "w3", "p"}) {
		t.Fatalf("walls %v, %v", s1.Walls, s2.Walls)
	}
}

func TestSpacesDangling(t *testing.T) {
	walls := append(spBox("w", 0), fjWall("p", [2]float64{2, 0}, [2]float64{2, 2}))
	got := fjBuild(t, walls...)
	if len(got.Spaces) != 1 {
		t.Fatalf("spaces %+v", got.Spaces)
	}
	spNear(t, "Area", got.Spaces[0].Quantities.Area, 12-0.2*2)
	spNear(t, "Perimeter", got.Spaces[0].Quantities.Perimeter, 14+2*2)
}

func TestSpacesFreeWall(t *testing.T) {
	walls := append(spBox("w", 0), fjWall("f", [2]float64{1, 1}, [2]float64{3, 1}))
	got := fjBuild(t, walls...)
	if len(got.Spaces) != 1 {
		t.Fatalf("spaces %+v", got.Spaces)
	}
	spNear(t, "Area", got.Spaces[0].Quantities.Area, 12)
}

func TestSpacesStoreys(t *testing.T) {
	walls := append(spBox("g", 0), spBox("u", 2.5)...)
	got := fjBuild(t, walls...)
	if len(got.Spaces) != 2 {
		t.Fatalf("spaces %+v", got.Spaces)
	}
	if got.Spaces[0].Walls[0] != "g1" || got.Spaces[1].Walls[0] != "u1" || got.Spaces[1].ID != "s2" {
		t.Fatalf("spaces %+v", got.Spaces)
	}
	for _, s := range got.Spaces {
		spNear(t, s.ID+" Area", s.Quantities.Area, 12)
	}
}

func TestSpacesSliver(t *testing.T) {
	// a's body grows to -y, b's to +y: 5 mm apart. c and d close the ends.
	got := fjBuild(t,
		fjWall("a", [2]float64{0, 0}, [2]float64{4, 0}),
		fjWall("b", [2]float64{4, 0.005}, [2]float64{0, 0.005}),
		fjWall("c", [2]float64{4, -0.4}, [2]float64{4, 0.405}),
		fjWall("d", [2]float64{0, 0.405}, [2]float64{0, -0.4}))
	if got.Spaces != nil {
		t.Fatalf("spaces %+v", got.Spaces)
	}
	sl := spChecks(got, CheckSliver)
	if len(sl) != 1 || !reflect.DeepEqual(sl[0].Walls, []string{"a", "c", "b", "d"}) {
		t.Fatalf("slivers %+v, joins %+v", sl, got.Joins)
	}
	if at := sl[0].At; math.Abs(at[0]-2) > 1e-9 || math.Abs(at[1]-0.0025) > 1e-9 {
		t.Fatalf("At %v", at)
	}
}

func TestSpacesOverlapGroup(t *testing.T) {
	walls := spBox("w", 0)
	// w1 and w4 run on past the corner and cross.
	walls[0].Edge[0], walls[3].Edge[1] = [2]float64{-1, 0}, [2]float64{0, -1}
	got := fjBuild(t, walls...)
	if got.Spaces != nil {
		t.Fatalf("spaces %+v", got.Spaces)
	}
	if len(spChecks(got, CheckOverlap)) == 0 {
		t.Fatalf("checks %+v", got.Checks)
	}
}

func TestSpacesHeights(t *testing.T) {
	walls := spBox("w", 0)
	walls[1].Height, walls[3].Height = 3, 3
	got := fjBuild(t, walls...)
	if len(got.Spaces) != 1 {
		t.Fatalf("spaces %+v", got.Spaces)
	}
	q := got.Spaces[0].Quantities
	spNear(t, "Volume", q.Volume, q.Area*2.5)
}

func TestSpacesDoorInOneRoom(t *testing.T) {
	walls := append(spBox("w", 0), fjWall("p", [2]float64{2, 0}, [2]float64{2, 3}))
	walls[0].Openings = []Opening{{Offset: 2.5, Width: 0.9, Height: 2.1}} // in s2's part of w1
	got := fjBuild(t, walls...)
	if len(got.Spaces) != 2 {
		t.Fatalf("spaces %+v", got.Spaces)
	}
	s1, s2 := got.Spaces[0].Quantities, got.Spaces[1].Quantities
	spNear(t, "s1 NetPerimeter", s1.NetPerimeter, s1.Perimeter)
	spNear(t, "s2 NetPerimeter", s2.NetPerimeter, s2.Perimeter-0.9)
}

func TestSpacesRotated(t *testing.T) {
	// The split box turned 30°: mitres and T ends carry float noise.
	walls := append(spBox("w", 0), fjWall("p", [2]float64{2, 0}, [2]float64{2, 3}))
	c, s := math.Cos(math.Pi/6), math.Sin(math.Pi/6)
	for i := range walls {
		for k, p := range walls[i].Edge {
			walls[i].Edge[k] = [2]float64{10 + p[0]*c - p[1]*s, 5 + p[0]*s + p[1]*c}
		}
	}
	got := fjBuild(t, walls...)
	if len(got.Spaces) != 2 {
		t.Fatalf("spaces %+v checks %+v", got.Spaces, got.Checks)
	}
	areas := []float64{got.Spaces[0].Quantities.Area, got.Spaces[1].Quantities.Area}
	sort.Float64s(areas)
	spNear(t, "smaller Area", areas[0], 1.8*3)
	spNear(t, "larger Area", areas[1], 6)
}

func TestSpacesOverlapOtherGroup(t *testing.T) {
	// f joins nothing and crosses w1: the box's own union holds no overlap.
	walls := append(spBox("w", 0), fjWall("f", [2]float64{2, -1}, [2]float64{2, 1}))
	got := fjBuild(t, walls...)
	if len(got.Spaces) != 1 {
		t.Fatalf("spaces %+v checks %+v", got.Spaces, got.Checks)
	}
	spNear(t, "Area", got.Spaces[0].Quantities.Area, 12)
	if ov := spChecks(got, CheckOverlap); len(ov) != 1 {
		t.Fatalf("overlaps %+v", ov)
	}
}

func TestSpacesManyRooms(t *testing.T) {
	// Columns run the full height; each row wall T-joins the columns on
	// either side, so every column between two rooms bounds both.
	const cols, rows = 180, 10
	var walls []PlanWall
	for c := 0; c <= cols; c++ {
		x := float64(c) * 4
		walls = append(walls, fjWall(fmt.Sprintf("c%d", c), [2]float64{x, -0.4}, [2]float64{x, rows*3 + 0.4}))
	}
	for r := 0; r <= rows; r++ {
		for c := 0; c < cols; c++ {
			x, y := float64(c)*4, float64(r)*3
			walls = append(walls, fjWall(fmt.Sprintf("r%d_%d", r, c), [2]float64{x + 0.2, y}, [2]float64{x + 4, y}))
		}
	}
	start := time.Now()
	got, err := BuildPlan(Plan{Walls: walls, FindJoins: true})
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("built %d walls in %v", len(walls), d)
	}
	if len(got.Spaces) != rows*cols {
		t.Fatalf("%d spaces, want %d", len(got.Spaces), rows*cols)
	}
	for _, s := range got.Spaces {
		if math.Abs(s.Quantities.Area-3.8*2.8) > 1e-9 {
			t.Fatalf("%s: area %v", s.ID, s.Quantities.Area)
		}
	}
}
