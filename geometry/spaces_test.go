package geometry

import (
	"fmt"
	"math"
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
