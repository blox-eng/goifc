package geometry

import (
	"errors"
	"math"
	"reflect"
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
	snapped, _, _ := findJoins([]PlanWall{a, b})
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
	snapped, corners, _ := findJoins([]PlanWall{w, p})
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
	b := fjWall("b", [2]float64{4, 0.001}, [2]float64{4, 3})
	b.Side = SideRight // a's end B lies within 2 mm of b's end A and of b's face x = 4
	_, corners, _ := findJoins([]PlanWall{a, b})
	if want := []corner{{a: 0, b: 1, endA: EndB, endB: EndA}}; !reflect.DeepEqual(corners, want) {
		t.Fatalf("corners = %+v, want %+v", corners, want)
	}
	a.Side = SideRight // so the corner agrees on its sides, and builds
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
	gaps := map[string]float64{"a": 0, "b": 0}
	for _, c := range got.Checks {
		if c.Kind != CheckOpenEnd || len(c.Walls) != 1 {
			t.Fatalf("check %+v", c)
		}
	}
	for _, c := range got.Checks {
		switch {
		case c.Walls[0] == "a" && c.At == [2]float64{4, 0}, c.Walls[0] == "b" && c.At == [2]float64{4.05, 0}:
			if math.Abs(c.Gap-0.05) > 1e-12 {
				t.Errorf("%+v: gap, want 0.05", c)
			}
		default:
			if c.Gap != 0 {
				t.Errorf("%+v: gap, want 0", c)
			}
		}
		gaps[c.Walls[0]]++
	}
	if gaps["a"] != 2 || gaps["b"] != 2 {
		t.Fatalf("checks per wall = %v", gaps)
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
	snapped, corners, _ := findJoins([]PlanWall{a, tiny})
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
	snapped, corners, _ := findJoins(walls)
	if len(corners) != 4 {
		t.Fatalf("corners = %+v", corners)
	}
	if got := snapped[3].Edge; got != [2][2]float64{{0, 3}, {0, 0}} {
		t.Fatalf("d = %v, want (0, 3) to (0, 0)", got)
	}
}
