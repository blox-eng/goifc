package geometry

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func ptBox(x, y float64) faceBox { return faceBox{x, x, y, y} }

func TestNearGridQuery(t *testing.T) {
	g := newNearGrid(gridWideCells)
	g.add(3, ptBox(1, 1))
	g.add(1, faceBox{0.9, 1.1, 5, 5})
	g.add(2, ptBox(40, 40))
	got := g.query([2]float64{1, 1}, 0.002, nil)
	if !slices.Contains(got, 3) || slices.Contains(got, 2) {
		t.Fatalf("query = %v, want 3 and not 2", got)
	}
	if !slices.IsSorted(got) || len(slices.Compact(slices.Clone(got))) != len(got) {
		t.Fatalf("query = %v, want ascending with no duplicates", got)
	}
}

func TestNearGridSuperset(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	g := newNearGrid(gridWideCells)
	boxes := make([]faceBox, 500)
	for i := range boxes {
		x, y := r.Float64()*50, r.Float64()*50
		boxes[i] = faceBox{x, x + r.Float64()*3, y, y + r.Float64()*3}
		g.add(i, boxes[i])
	}
	var buf []int
	for range 500 {
		p := [2]float64{r.Float64()*54 - 2, r.Float64()*54 - 2}
		for _, rad := range []float64{0.002, 0.5} {
			buf = g.query(p, rad, buf)
			for i, b := range boxes {
				if b.dist(p) <= rad && !slices.Contains(buf, i) {
					t.Fatalf("box %d at %v from %v (r %v) missing from %v", i, b.dist(p), p, rad, buf)
				}
			}
		}
	}
}

func TestNearGridWide(t *testing.T) {
	g := newNearGrid(gridWideCells)
	g.add(7, faceBox{0, 1000, 0, 1000})
	if len(g.cells) != 0 {
		t.Fatalf("a 1 km box filled %d cells, want 0", len(g.cells))
	}
	for _, p := range [][2]float64{{500, 500}, {-3, 2000}} {
		if got := g.query(p, 0.5, nil); !slices.Equal(got, []int{7}) {
			t.Fatalf("query(%v) = %v, want [7]", p, got)
		}
	}
}

func TestNearGridBrute(t *testing.T) {
	g := newNearGrid(0)
	g.add(5, ptBox(0, 0))
	g.add(0, ptBox(100, 100))
	g.add(2, ptBox(-50, 7))
	if got := g.query([2]float64{9, 9}, 0.002, nil); !slices.Equal(got, []int{0, 2, 5}) {
		t.Fatalf("query = %v, want [0 2 5]", got)
	}
}

func TestNearGridFar(t *testing.T) {
	g := newNearGrid(gridWideCells)
	g.add(1, ptBox(1e7, -1e7))
	g.add(2, ptBox(1e300, 1e300))
	g.add(3, ptBox(-1e300, 5))
	for id, p := range map[int][2]float64{1: {1e7, -1e7}, 2: {1e300, 1e300}, 3: {-1e300, 5}} {
		if got := g.query(p, 0.5, nil); !slices.Contains(got, id) {
			t.Fatalf("query(%v) = %v, want %d", p, got, id)
		}
	}
}
