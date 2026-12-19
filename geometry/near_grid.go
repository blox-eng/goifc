package geometry

import (
	"math"
	"slices"
)

// gridWideCells is the most cells a box fills in a nearGrid. A bigger box,
// such as a long diagonal wall, goes on the wide list that every query
// returns, so memory stays bounded.
const gridWideCells = 256

// nearGrid finds the items near a point in plan without a pass over all of
// them. A query returns a superset of the items whose box is within the
// radius: the callers still apply their own distance checks, so the grid
// changes how fast they run and never what they find.
type nearGrid struct {
	cells     map[[2]int64][]int
	wide      []int
	wideCells int
}

// newNearGrid makes an empty grid. With wideCells 0 every item is wide and
// each query returns every item: the search the grid replaces.
func newNearGrid(wideCells int) *nearGrid {
	return &nearGrid{cells: map[[2]int64][]int{}, wideCells: wideCells}
}

// gridCell is the cell of coordinate v. It is clamped well inside the int64
// range, so a far-away coordinate shares a cell instead of overflowing.
func gridCell(v float64) int64 {
	return int64(max(-(1 << 62), min(1<<62, math.Floor(v/openEndReach))))
}

func (g *nearGrid) add(id int, b faceBox) {
	n := (math.Floor(b.maxX/openEndReach) - math.Floor(b.minX/openEndReach) + 1) *
		(math.Floor(b.maxY/openEndReach) - math.Floor(b.minY/openEndReach) + 1)
	if !(n <= float64(g.wideCells)) { // also true for NaN
		g.wide = append(g.wide, id)
		return
	}
	for x := gridCell(b.minX); x <= gridCell(b.maxX); x++ {
		for y := gridCell(b.minY); y <= gridCell(b.maxY); y++ {
			g.cells[[2]int64{x, y}] = append(g.cells[[2]int64{x, y}], id)
		}
	}
}

// query returns the ids whose cells meet the square p ± r, and the wide
// ones, ascending and without duplicates. It reuses buf.
func (g *nearGrid) query(p [2]float64, r float64, buf []int) []int {
	buf = append(buf[:0], g.wide...)
	for x := gridCell(p[0] - r); x <= gridCell(p[0]+r); x++ {
		for y := gridCell(p[1] - r); y <= gridCell(p[1]+r); y++ {
			buf = append(buf, g.cells[[2]int64{x, y}]...)
		}
	}
	slices.Sort(buf)
	return slices.Compact(buf)
}
