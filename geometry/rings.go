package geometry

import (
	"math"
	"sort"
)

// ringSeg is one boundary segment of a union, from a to b, on the outline of
// polygon poly.
type ringSeg struct {
	a, b [2]float64
	poly int
}

// unionRings returns the boundary rings of the union of counter-clockwise
// polygons that touch but do not overlap. Points within joinTol are one
// point, and an edge is split at every point lying on it within joinTol, so
// two polygons sharing part of an edge cancel along it. The outer boundary
// comes out counter-clockwise, holes clockwise. At a point where rings meet,
// the walk takes the most clockwise turn, so holes that touch stay apart.
// open holds any walk that did not close; touching footprints leave none,
// so one is not expected.
func unionRings(polys [][][2]float64) (rings, open [][]ringSeg) {
	pts, ids := mergePoints(polys)
	byX := make([]int, len(pts))
	for i := range byX {
		byX[i] = i
	}
	sort.Slice(byX, func(a, b int) bool { return pts[byX[a]][0] < pts[byX[b]][0] })

	type seg struct{ a, b, poly int }
	var segs []seg
	for p, ring := range ids {
		for k, a := range ring {
			b := ring[(k+1)%len(ring)]
			if a == b {
				continue
			}
			prev := a
			for _, v := range pointsOn(pts, byX, a, b) {
				segs = append(segs, seg{prev, v, p})
				prev = v
			}
			segs = append(segs, seg{prev, b, p})
		}
	}

	count := map[[2]int]int{}
	for _, s := range segs {
		count[[2]int{s.a, s.b}]++
	}
	left := map[[2]int]int{}
	for k, n := range count {
		left[k] = n - count[[2]int{k[1], k[0]}]
	}
	var kept []seg
	out := make([][]int, len(pts))
	for _, s := range segs {
		if k := [2]int{s.a, s.b}; left[k] > 0 {
			left[k]--
			out[s.a] = append(out[s.a], len(kept))
			kept = append(kept, s)
		}
	}

	used := make([]bool, len(kept))
	for start := range kept {
		if used[start] {
			continue
		}
		var walk []int
		cur := start
		for {
			used[cur] = true
			walk = append(walk, cur)
			s := kept[cur]
			in := sub2(pts[s.b], pts[s.a])
			next, best := -1, math.Inf(1)
			for _, n := range out[s.b] {
				if used[n] && n != start {
					continue
				}
				o := sub2(pts[kept[n].b], pts[s.b])
				if turn := math.Atan2(cross2(in, o), in[0]*o[0]+in[1]*o[1]); turn < best {
					next, best = n, turn
				}
			}
			if next == -1 || next == start {
				ring := make([]ringSeg, len(walk))
				for i, w := range walk {
					ring[i] = ringSeg{pts[kept[w].a], pts[kept[w].b], kept[w].poly}
				}
				if next == start {
					rings = append(rings, ring)
				} else {
					open = append(open, ring)
				}
				break
			}
			cur = next
		}
	}
	return rings, open
}

// mergePoints gives every polygon vertex the index of the first point within
// joinTol of it, so the kept points lie more than joinTol apart.
func mergePoints(polys [][][2]float64) ([][2]float64, [][]int) {
	var pts [][2]float64
	grid := map[[2]int64][]int{}
	cell := func(p [2]float64) [2]int64 {
		return [2]int64{int64(math.Floor(p[0] / joinTol)), int64(math.Floor(p[1] / joinTol))}
	}
	ids := make([][]int, len(polys))
	for i, ring := range polys {
		for _, p := range ring {
			c, id := cell(p), -1
		search:
			for dx := int64(-1); dx <= 1; dx++ {
				for dy := int64(-1); dy <= 1; dy++ {
					for _, q := range grid[[2]int64{c[0] + dx, c[1] + dy}] {
						if math.Hypot(pts[q][0]-p[0], pts[q][1]-p[1]) <= joinTol {
							id = q
							break search
						}
					}
				}
			}
			if id == -1 {
				id = len(pts)
				pts = append(pts, p)
				grid[c] = append(grid[c], id)
			}
			ids[i] = append(ids[i], id)
		}
	}
	return pts, ids
}

// pointsOn returns the points other than a and b within joinTol of the
// segment a-b, ordered from a. byX orders the points by x.
func pointsOn(pts [][2]float64, byX []int, a, b int) []int {
	pa, pb := pts[a], pts[b]
	d := sub2(pb, pa)
	l2 := d[0]*d[0] + d[1]*d[1]
	lo, hi := math.Min(pa[0], pb[0])-joinTol, math.Max(pa[0], pb[0])+joinTol
	minY, maxY := math.Min(pa[1], pb[1])-joinTol, math.Max(pa[1], pb[1])+joinTol
	type hit struct {
		id int
		t  float64
	}
	var hits []hit
	for k := sort.Search(len(byX), func(k int) bool { return pts[byX[k]][0] >= lo }); k < len(byX); k++ {
		v := byX[k]
		p := pts[v]
		if p[0] > hi {
			break
		}
		if v == a || v == b || p[1] < minY || p[1] > maxY {
			continue
		}
		w := sub2(p, pa)
		t := (w[0]*d[0] + w[1]*d[1]) / l2
		if t <= 0 || t >= 1 || math.Abs(cross2(d, w))/math.Sqrt(l2) > joinTol {
			continue
		}
		hits = append(hits, hit{v, t})
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].t < hits[j].t })
	out := make([]int, len(hits))
	for i, h := range hits {
		out[i] = h.id
	}
	return out
}

func sub2(a, b [2]float64) [2]float64 { return [2]float64{a[0] - b[0], a[1] - b[1]} }
