package geometry

import (
	"fmt"
	"math"
	"slices"
	"sort"
)

// overlapArea is the plan area, in m², above which two walls overlap.
const overlapArea = 1e-4

// maxOverlapChecks is how many overlap checks one plan lists.
const maxOverlapChecks = 1000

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
// of plan, or whose outlines cross, while their heights overlap, in wall order. fps are the walls'
// footprints. It lists the first maxOverlapChecks+1 pairs; when there are
// more, the last listed has Reason more_not_listed, and the pairs after it
// are not clipped.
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
	before := func(a, b hit) bool { return a.i < b.i || a.i == b.i && a.j < b.j }
	// One past the listed pairs, to tell whether any is left out.
	const keep = maxOverlapChecks + 2
	var hits []hit
	// Once full, last is the keep-th hit in wall order: a pair after it
	// cannot be listed, so it is not clipped.
	var (
		last hit
		full bool
	)
	prune := func() {
		sort.Slice(hits, func(a, b int) bool { return before(hits[a], hits[b]) })
		if len(hits) > keep {
			hits = hits[:keep]
		}
		if full = len(hits) == keep; full {
			last = hits[keep-1]
		}
	}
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
			h := hit{i: min(i, j), j: max(i, j)}
			if full && !before(h, last) {
				continue
			}
			common := clipConvex(fps[i], fps[j])
			if len(common) < 3 || math.Abs(signedArea(common)) <= overlapArea && !outlinesCross(fps[i], fps[j]) {
				continue
			}
			h.at = centroid(common)
			hits = append(hits, h)
			if len(hits) >= 4*keep {
				prune()
			}
		}
	}
	prune()
	var out []PlanCheck
	for k, h := range hits[:min(len(hits), maxOverlapChecks+1)] {
		c := PlanCheck{Kind: CheckOverlap, Walls: []string{walls[h.i].ID, walls[h.j].ID}, At: h.at}
		if k == maxOverlapChecks && len(hits) == keep {
			c.Reason = "more_not_listed"
		}
		out = append(out, c)
	}
	return out
}

// outlinesCross reports whether an edge of a crosses an edge of b with each
// edge's ends more than joinTol from the other's line. Such a crossing lies
// more than joinTol from both edges' ends, where the room walk would not
// split the edges, so even a small overlap there would merge two rooms.
func outlinesCross(a, b [][2]float64) bool {
	side := func(p, q, r [2]float64) float64 { // r's signed distance from line pq
		return cross2(sub2(q, p), sub2(r, p)) / math.Hypot(q[0]-p[0], q[1]-p[1])
	}
	apart := func(x, y float64) bool { return x > joinTol && y < -joinTol || x < -joinTol && y > joinTol }
	for k := range a {
		p, q := a[k], a[(k+1)%len(a)]
		for m := range b {
			r, s := b[m], b[(m+1)%len(b)]
			if apart(side(p, q, r), side(p, q, s)) && apart(side(r, s, p), side(r, s, q)) {
				return true
			}
		}
	}
	return false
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

// minSpaceArea is the plan area, in m², below which a hole is a sliver.
const minSpaceArea = 0.1

// findSpaces finds the rooms that joined walls enclose: the holes in the
// union of each group's footprints, where joins and runs (walls that meet in
// line) connect a group. A group with
// an overlap check finds none, and a plan whose overlaps are not all listed
// finds none at all. built holds each wall's edge, span and
// openings as built, fps its footprint. A hole under minSpaceArea is a
// sliver check instead, and a boundary that does not close is an open_ring
// check.
func findSpaces(walls []PlanWall, built []trimmedWall, fps [][][2]float64, joins []FoundJoin, runs [][2]int, checks []PlanCheck) ([]BuiltSpace, []PlanCheck) {
	if slices.ContainsFunc(checks, func(c PlanCheck) bool { return c.Kind == CheckOverlap && c.Reason == "more_not_listed" }) {
		return nil, nil
	}
	index := make(map[string]int, len(walls))
	parent := make([]int, len(walls))
	for i, it := range walls {
		index[it.ID], parent[i] = i, i
	}
	var root func(int) int
	root = func(i int) int {
		if parent[i] != i {
			parent[i] = root(parent[i])
		}
		return parent[i]
	}
	for _, j := range joins {
		parent[root(index[j.Wall])] = root(index[j.To])
	}
	for _, r := range runs {
		parent[root(r[0])] = root(r[1])
	}
	// Only an overlap inside a group breaks its union; a wall of another
	// group crossing it does not.
	overlapped := map[int]bool{}
	for _, c := range checks {
		if c.Kind == CheckOverlap && root(index[c.Walls[0]]) == root(index[c.Walls[1]]) {
			overlapped[root(index[c.Walls[0]])] = true
		}
	}
	var groups [][]int
	groupOf := map[int]int{}
	for i := range walls {
		r := root(i)
		g, ok := groupOf[r]
		if !ok {
			g = len(groups)
			groupOf[r] = g
			groups = append(groups, nil)
		}
		groups[g] = append(groups[g], i)
	}

	var spaces []BuiltSpace
	var slivers []PlanCheck
	for _, members := range groups {
		if overlapped[root(members[0])] {
			continue
		}
		polys := make([][][2]float64, len(members))
		for k, i := range members {
			polys[k] = fps[i]
		}
		rings, open := unionRings(polys)
		for _, chain := range open {
			slivers = append(slivers, PlanCheck{Kind: CheckOpenRing, Walls: ringWalls(walls, members, chain), At: chain[0].a})
		}
		for _, ring := range rings {
			ring = asHole(ring)
			if ring == nil {
				continue
			}
			ids := ringWalls(walls, members, ring)
			outline := ringOutline(ring)
			area := signedArea(outline)
			if area < minSpaceArea {
				slivers = append(slivers, PlanCheck{Kind: CheckSliver, Walls: ids, At: centroid(outline)})
				continue
			}
			spaces = append(spaces, BuiltSpace{Walls: ids, Outline: outline, Quantities: spaceQuantities(walls, built, members, ring, area)})
		}
	}
	sort.SliceStable(spaces, func(a, b int) bool { return lowerLeft(spaces[a].Outline[0], spaces[b].Outline[0]) })
	for i := range spaces {
		spaces[i].ID = fmt.Sprintf("s%d", i+1)
	}
	return spaces, slivers
}

// ringWalls are the IDs of the walls along ring, each once, in ring order.
func ringWalls(walls []PlanWall, members []int, ring []ringSeg) []string {
	var ids []string
	seen := map[int]bool{}
	for _, s := range ring {
		if i := members[s.poly]; !seen[i] {
			seen[i] = true
			ids = append(ids, walls[i].ID)
		}
	}
	return ids
}

// asHole turns a clockwise ring counter-clockwise, starting at its
// lowest-leftmost point. It returns nil for any other ring.
func asHole(ring []ringSeg) []ringSeg {
	var a float64
	for _, s := range ring {
		a += cross2(s.a, s.b)
	}
	if a >= 0 {
		return nil
	}
	n := len(ring)
	out := make([]ringSeg, n)
	first := 0
	for i, s := range ring {
		out[n-1-i] = ringSeg{s.b, s.a, s.poly}
	}
	for i, s := range out {
		if lowerLeft(s.a, out[first].a) {
			first = i
		}
	}
	return append(out[first:], out[:first]...)
}

// lowerLeft orders points by y, then x, taking float noise as equal.
func lowerLeft(p, q [2]float64) bool {
	const eps = 1e-9
	if math.Abs(p[1]-q[1]) > eps {
		return p[1] < q[1]
	}
	return p[0] < q[0]-eps
}

// ringOutline is a ring's points without those that lie straight on between
// their neighbours. The first point is a corner, so it stays.
func ringOutline(ring []ringSeg) [][2]float64 {
	out := [][2]float64{ring[0].a}
	for i := 1; i < len(ring); i++ {
		p, next := ring[i].a, ring[i].b
		last := out[len(out)-1]
		d := sub2(next, last)
		if l := math.Hypot(d[0], d[1]); l > 0 && math.Abs(cross2(d, sub2(p, last)))/l < 1e-9 {
			continue
		}
		out = append(out, p)
	}
	return out
}

// spaceQuantities measures a found room. NetPerimeter takes off the part of
// each door (sill 0) that lies on the ring; Volume runs from the highest base
// to the lowest top of the walls on the ring.
func spaceQuantities(walls []PlanWall, built []trimmedWall, members []int, ring []ringSeg, area float64) RoomQuantities {
	q := RoomQuantities{Area: area}
	bottom, top := math.Inf(-1), math.Inf(1)
	for _, s := range ring {
		d := sub2(s.b, s.a)
		q.Perimeter += math.Hypot(d[0], d[1])
		i := members[s.poly]
		it, tw := walls[i], built[i]
		bottom, top = math.Max(bottom, it.Base), math.Min(top, it.Base+it.Height)
		f := newWallFrame(tw.edge[0], tw.edge[1], it.Side)
		t := totalThickness(it.Thickness, it.Layers)
		at := func(p [2]float64) (along, across float64) {
			w := sub2(p, tw.edge[0])
			return w[0]*f.u[0] + w[1]*f.u[1], w[0]*f.g[0] + w[1]*f.g[1]
		}
		sa, da := at(s.a)
		sb, db := at(s.b)
		onFace := math.Abs(da) <= joinTol && math.Abs(db) <= joinTol || math.Abs(da-t) <= joinTol && math.Abs(db-t) <= joinTol
		if !onFace {
			continue
		}
		lo, hi := math.Min(sa, sb), math.Max(sa, sb)
		for _, o := range tw.ops {
			if o.Sill == 0 {
				q.NetPerimeter -= max(0, math.Min(hi, o.Offset+o.Width)-math.Max(lo, o.Offset))
			}
		}
	}
	q.NetPerimeter += q.Perimeter
	q.Volume = area * max(0, top-bottom)
	return q
}
