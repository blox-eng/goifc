package geometry

import (
	"math"
	"slices"
)

// joinTol is the distance within which two wall ends are the same point, and
// within which an end lies on a face, for a found join.
const joinTol = 2e-3

// openEndReach is how far an open end looks for the wall it nearly meets.
const openEndReach = 0.5

// FoundJoin is one end of a wall that FindJoins joined to another wall. At
// names the part of the other wall it meets: "start" or "end" of its edge at
// a corner, "path" along its face at a T. A corner gives two entries, one per
// wall; a T gives one.
type FoundJoin struct {
	Wall string
	End  End
	To   string
	At   string
}

// The kinds of PlanCheck.
const (
	CheckOpenEnd       = "open_end"       // a wall end that meets no wall
	CheckOverlap       = "overlap"        // two walls cover the same ground
	CheckUnjoined      = "unjoined"       // a found join that could not be built
	CheckCrowdedCorner = "crowded_corner" // three or more ends at one point
	CheckSliver        = "sliver"         // a gap too small to be a room
)

// PlanCheck is something about a plan that looks wrong but does not stop it
// building. Gap is, for an open end, the distance to the nearest wall within
// 0.5 m, else 0.
type PlanCheck struct {
	Kind, Reason string
	Walls        []string
	At           [2]float64
	Gap          float64
}

// corner is two wall ends that meet at a point: walls a before b, in the
// plan's wall order.
type corner struct {
	a, b       int
	endA, endB End
}

type endState int

const (
	endOpen endState = iota
	endCorner
	endStraight
	endCrowded
	endT
)

func (e End) index() int { return int(e) - 1 }

func (e End) name() string {
	if e == EndA {
		return "start"
	}
	return "end"
}

func finiteEdge(w PlanWall) bool {
	for _, p := range w.Edge {
		for _, v := range p {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return false
			}
		}
	}
	return true
}

// findJoins finds where loose walls meet: corners and T ends. It returns the
// walls with their ends snapped (the input is not changed), the corners, and
// the checks. A T end comes back as a Join on its snapped copy, its end on
// the face; a corner's later end is moved onto the earlier one. Walls are
// scanned in order, end A before end B.
func findJoins(walls []PlanWall) (snapped []PlanWall, corners []corner, checks []PlanCheck) {
	snapped = slices.Clone(walls)
	n := len(walls)
	usable := make([]bool, n)
	for i, w := range walls {
		usable[i] = finiteEdge(w) && math.Hypot(w.Edge[1][0]-w.Edge[0][0], w.Edge[1][1]-w.Edge[0][1]) > joinTol
	}
	overlaps := func(i, j int) bool {
		lo := math.Max(walls[i].Base, walls[j].Base)
		hi := math.Min(walls[i].Base+walls[i].Height, walls[j].Base+walls[j].Height)
		return hi-lo > joinTol
	}
	point := func(i int, e End) [2]float64 { return endPoint(walls[i].Edge, e) }
	// inward is the unit vector from end e of wall i along the wall.
	inward := func(i int, e End) [2]float64 {
		a, b := walls[i].Edge[0], walls[i].Edge[1]
		if e == EndA {
			a, b = b, a
		}
		l := math.Hypot(b[0]-a[0], b[1]-a[1])
		return [2]float64{(a[0] - b[0]) / l, (a[1] - b[1]) / l}
	}
	// near lists the ends of other usable, overlapping walls within joinTol of end e of wall i.
	type ref struct {
		wall int
		end  End
	}
	near := func(i int, e End) []ref {
		var out []ref
		p := point(i, e)
		for j := range walls {
			if j == i || !usable[j] || !overlaps(i, j) {
				continue
			}
			for _, f := range [2]End{EndA, EndB} {
				q := point(j, f)
				if math.Hypot(p[0]-q[0], p[1]-q[1]) <= joinTol {
					out = append(out, ref{j, f})
				}
			}
		}
		return out
	}

	state := make([][2]endState, n)
	crowded := make([][2][]ref, n)
	for i := range walls {
		if !usable[i] {
			continue
		}
		for _, e := range [2]End{EndA, EndB} {
			if state[i][e.index()] != endOpen {
				continue
			}
			others := near(i, e)
			switch {
			case len(others) > 1:
				state[i][e.index()] = endCrowded
				crowded[i][e.index()] = others
			case len(others) == 1:
				o := others[0]
				if len(near(o.wall, o.end)) != 1 {
					state[i][e.index()] = endCrowded
					crowded[i][e.index()] = others
					break
				}
				u, v := inward(i, e), inward(o.wall, o.end)
				dot := u[0]*v[0] + u[1]*v[1]
				switch {
				case dot < -math.Cos(minJoinAngle):
					state[i][e.index()], state[o.wall][o.end.index()] = endStraight, endStraight
				case dot <= math.Cos(minJoinAngle):
					state[i][e.index()], state[o.wall][o.end.index()] = endCorner, endCorner
					if o.wall > i {
						corners = append(corners, corner{a: i, b: o.wall, endA: e, endB: o.end})
					}
				}
			}
		}
	}
	for _, c := range corners {
		snapped[c.b].Edge = walls[c.b].Edge
		snapped[c.b].Edge[c.endB.index()] = snapped[c.a].Edge[c.endA.index()]
	}

	// T ends: project onto the face of a wall the end lies on.
	for i := range walls {
		if !usable[i] {
			continue
		}
		for _, e := range [2]End{EndA, EndB} {
			if state[i][e.index()] != endOpen {
				continue
			}
			if j, p, ok := findT(snapped, usable, overlaps, i, e); ok {
				snapped[i].Edge[e.index()] = p
				snapped[i].Joins = append(snapped[i].Joins, Join{End: e, Wall: walls[j].ID})
				state[i][e.index()] = endT
			}
		}
	}

	reported := map[[2]int]bool{}
	for i, w := range walls {
		if !usable[i] {
			continue
		}
		for _, e := range [2]End{EndA, EndB} {
			switch state[i][e.index()] {
			case endOpen:
				checks = append(checks, PlanCheck{
					Kind: CheckOpenEnd, Reason: "this end meets no wall",
					Walls: []string{w.ID}, At: point(i, e), Gap: openEndGap(walls, usable, overlaps, i, e),
				})
			case endCrowded:
				members := append([]ref{{i, e}}, crowded[i][e.index()]...)
				if slices.ContainsFunc(members, func(r ref) bool { return reported[[2]int{r.wall, r.end.index()}] }) {
					continue
				}
				var ids []string
				slices.SortFunc(members, func(a, b ref) int { return a.wall - b.wall })
				for _, r := range members {
					reported[[2]int{r.wall, r.end.index()}] = true
					if !slices.Contains(ids, walls[r.wall].ID) {
						ids = append(ids, walls[r.wall].ID)
					}
				}
				checks = append(checks, PlanCheck{
					Kind: CheckCrowdedCorner, Reason: "three or more wall ends meet at one point",
					Walls: ids, At: point(i, e),
				})
			}
		}
	}
	return snapped, corners, checks
}

// findT finds a face of another wall that end e of wall i lies on, with the
// end projected onto it along the wall's own axis.
func findT(walls []PlanWall, usable []bool, overlaps func(i, j int) bool, i int, e End) (int, [2]float64, bool) {
	it := walls[i]
	a, b := it.Edge[0], it.Edge[1]
	end, from := b, a
	if e == EndA {
		end, from = a, b
	}
	l := math.Hypot(b[0]-a[0], b[1]-a[1])
	in := [2]float64{(from[0] - end[0]) / l, (from[1] - end[1]) / l}
	for j, o := range walls {
		if j == i || !usable[j] || !overlaps(i, j) {
			continue
		}
		ol := math.Hypot(o.Edge[1][0]-o.Edge[0][0], o.Edge[1][1]-o.Edge[0][1])
		for _, f := range wallFaces(o.ID, o.Edge[0], o.Edge[1], o.Base, o.Height, totalThickness(o.Thickness, o.Layers), o.Side, wallSpan{ol, 0, ol}) {
			d := f.depth(end)
			n := f.outward()
			if math.Abs(d) > joinTol || in[0]*n[0]+in[1]*n[1] <= 0 ||
				math.Abs(in[0]*f.frame.u[0]+in[1]*f.frame.u[1]) > math.Cos(minJoinAngle)+1e-12 {
				continue
			}
			// Moving the end by s along -in changes depth by -s·(in·g); solve for depth 0.
			s := d / (in[0]*f.frame.g[0] + in[1]*f.frame.g[1])
			p := [2]float64{end[0] - in[0]*s, end[1] - in[1]*s}
			if along := (p[0]-f.origin[0])*f.frame.u[0] + (p[1]-f.origin[1])*f.frame.u[1]; along < f.start || along > f.end {
				continue
			}
			return j, p, true
		}
	}
	return 0, [2]float64{}, false
}

// openEndGap is the distance from end e of wall i to the nearest end or face
// segment of another wall within openEndReach, else 0.
func openEndGap(walls []PlanWall, usable []bool, overlaps func(i, j int) bool, i int, e End) float64 {
	p := endPoint(walls[i].Edge, e)
	best := math.Inf(1)
	for j, o := range walls {
		if j == i || !usable[j] || !overlaps(i, j) {
			continue
		}
		ol := math.Hypot(o.Edge[1][0]-o.Edge[0][0], o.Edge[1][1]-o.Edge[0][1])
		for _, f := range wallFaces(o.ID, o.Edge[0], o.Edge[1], o.Base, o.Height, totalThickness(o.Thickness, o.Layers), o.Side, wallSpan{ol, 0, ol}) {
			a := [2]float64{f.origin[0] + f.frame.u[0]*f.start + f.frame.g[0]*f.offset, f.origin[1] + f.frame.u[1]*f.start + f.frame.g[1]*f.offset}
			b := [2]float64{f.origin[0] + f.frame.u[0]*f.end + f.frame.g[0]*f.offset, f.origin[1] + f.frame.u[1]*f.end + f.frame.g[1]*f.offset}
			best = math.Min(best, distToSegment(p, a, b))
		}
	}
	if best > openEndReach {
		return 0
	}
	return best
}

func distToSegment(p, a, b [2]float64) float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	t := ((p[0]-a[0])*dx + (p[1]-a[1])*dy) / (dx*dx + dy*dy)
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(p[0]-a[0]-t*dx, p[1]-a[1]-t*dy)
}

// foundJoins lists the joins findJoins made, corners first, then T ends.
func foundJoins(walls []PlanWall, corners []corner, snapped []PlanWall) []FoundJoin {
	var out []FoundJoin
	for _, c := range corners {
		out = append(out,
			FoundJoin{Wall: walls[c.a].ID, End: c.endA, To: walls[c.b].ID, At: c.endB.name()},
			FoundJoin{Wall: walls[c.b].ID, End: c.endB, To: walls[c.a].ID, At: c.endA.name()})
	}
	for _, w := range snapped {
		for _, j := range w.Joins {
			out = append(out, FoundJoin{Wall: w.ID, End: j.End, To: j.Wall, At: "path"})
		}
	}
	return out
}
