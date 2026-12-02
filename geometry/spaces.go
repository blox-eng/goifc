package geometry

import (
	"math"
	"sort"
)

// overlapArea is the plan area, in m², above which two walls overlap.
const overlapArea = 1e-4

// footprint is a wall's plan outline, counter-clockwise: the measured face
// over [0, length] and the far face over [otherStart, otherEnd] a total
// thickness away, on the growth side. edge is the wall's snapped or trimmed
// edge, span its faces' extents along it.
func footprint(it PlanWall, edge [2][2]float64, span wallSpan) [][2]float64 {
	f := newWallFrame(edge[0], edge[1], it.Side)
	t := totalThickness(it.Thickness, it.Layers)
	at := func(s, d float64) [2]float64 {
		return [2]float64{edge[0][0] + f.u[0]*s + f.g[0]*d, edge[0][1] + f.u[1]*s + f.g[1]*d}
	}
	ring := [][2]float64{at(0, 0), at(span.length, 0), at(span.otherEnd, t), at(span.otherStart, t)}
	if signedArea(ring) < 0 {
		ring[1], ring[3] = ring[3], ring[1]
	}
	return ring
}

// wallOverlaps reports each pair of walls whose bodies share more than overlapArea
// of plan while their heights overlap. fps are the walls' footprints.
func wallOverlaps(walls []PlanWall, fps [][][2]float64) []PlanCheck {
	type box struct{ minX, maxX, minY, maxY float64 }
	boxes := make([]box, len(walls))
	order := make([]int, len(walls))
	for i, ring := range fps {
		order[i] = i
		b := box{math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)}
		for _, p := range ring {
			b.minX, b.maxX = math.Min(b.minX, p[0]), math.Max(b.maxX, p[0])
			b.minY, b.maxY = math.Min(b.minY, p[1]), math.Max(b.maxY, p[1])
		}
		boxes[i] = b
	}
	sort.Slice(order, func(a, b int) bool { return boxes[order[a]].minX < boxes[order[b]].minX })
	type hit struct {
		i, j int
		at   [2]float64
	}
	var hits []hit
	var active []int
	for _, j := range order {
		kept := active[:0]
		for _, i := range active {
			if boxes[i].maxX > boxes[j].minX {
				kept = append(kept, i)
			}
		}
		active = append(kept, j)
		for _, i := range kept {
			a, b := walls[i], walls[j]
			if boxes[i].maxY <= boxes[j].minY || boxes[j].maxY <= boxes[i].minY {
				continue
			}
			if math.Min(a.Base+a.Height, b.Base+b.Height)-math.Max(a.Base, b.Base) <= joinTol {
				continue
			}
			common := clipConvex(fps[i], fps[j])
			if len(common) < 3 || math.Abs(signedArea(common)) <= overlapArea {
				continue
			}
			lo, hi := min(i, j), max(i, j)
			hits = append(hits, hit{lo, hi, centroid(common)})
		}
	}
	sort.Slice(hits, func(a, b int) bool {
		if hits[a].i != hits[b].i {
			return hits[a].i < hits[b].i
		}
		return hits[a].j < hits[b].j
	})
	var out []PlanCheck
	for _, h := range hits {
		out = append(out, PlanCheck{Kind: CheckOverlap, Walls: []string{walls[h.i].ID, walls[h.j].ID}, At: h.at})
	}
	return out
}

// clipConvex is subject cut to clip, both convex and counter-clockwise
// (Sutherland-Hodgman).
func clipConvex(subject, clip [][2]float64) [][2]float64 {
	out := subject
	for k := range clip {
		a, b := clip[k], clip[(k+1)%len(clip)]
		side := func(p [2]float64) float64 { return (b[0]-a[0])*(p[1]-a[1]) - (b[1]-a[1])*(p[0]-a[0]) }
		in := out
		out = nil
		for i, p := range in {
			q := in[(i+1)%len(in)]
			sp, sq := side(p), side(q)
			if sp >= 0 {
				out = append(out, p)
			}
			if (sp >= 0) != (sq >= 0) {
				s := sp / (sp - sq)
				out = append(out, [2]float64{p[0] + (q[0]-p[0])*s, p[1] + (q[1]-p[1])*s})
			}
		}
		if len(out) == 0 {
			return nil
		}
	}
	return out
}

// centroid is the area centroid of a simple polygon.
func centroid(ring [][2]float64) [2]float64 {
	var cx, cy, a float64
	for i, p := range ring {
		q := ring[(i+1)%len(ring)]
		c := p[0]*q[1] - q[0]*p[1]
		a += c
		cx += (p[0] + q[0]) * c
		cy += (p[1] + q[1]) * c
	}
	return [2]float64{cx / (3 * a), cy / (3 * a)}
}
