package geometry

import (
	"errors"
	"math"
	"slices"
)

// joinTol is the distance within which two points are one: in rings and
// rooms, storey overlaps, seams, and the shortest wall a plan joins.
const joinTol = 2e-3

// gapTol is the distance within which a found join takes two wall ends as one
// point, or an end as on a face, so a plan drawn by hand or rounded to the
// centimetre still closes.
const gapTol = 1e-2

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
	CheckOpenRing      = "open_ring"      // a room boundary that did not close; not expected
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
	endRefused // a weld refused with an unjoined check
	endRunT    // a T candidate at the end of a straight run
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
// walls with their ends snapped (the input is not changed), the corners, the
// checks and the seams. A T end comes back as a Join on its snapped copy, its
// end on the face; a corner's later end is moved onto the earlier one. Where
// three ends meet and two run on in line, the third is a T on the run, and
// seams names, by wall index and end index, the run wall its strip may cross
// into. runs are the pairs of walls, by index, whose ends meet in line; they
// make no join but bound the same rooms. Walls are scanned in order, end A
// before end B.
func findJoins(walls []PlanWall) (snapped []PlanWall, corners []corner, checks []PlanCheck, seams map[[2]int]string, runs [][2]int) {
	return findJoinsWith(walls, gridWideCells)
}

// findJoinsWith is findJoins with the nearGrid's wide limit; with 0 every
// search visits every wall, which tests compare against.
func findJoinsWith(walls []PlanWall, wideCells int) (snapped []PlanWall, corners []corner, checks []PlanCheck, seams map[[2]int]string, runs [][2]int) {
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
	// near lists the ends of other usable, overlapping walls within gapTol of end e of wall i.
	type ref struct {
		wall int
		end  End
	}
	// endGrid holds end f of usable wall j as id 2j+f.index(), so ascending
	// ids visit walls in order, end A before end B.
	endGrid := newNearGrid(wideCells)
	for j := range walls {
		if usable[j] {
			for _, f := range [2]End{EndA, EndB} {
				q := point(j, f)
				endGrid.add(2*j+f.index(), faceBox{q[0], q[0], q[1], q[1]})
			}
		}
	}
	var nearBuf []int
	near := func(i int, e End) []ref {
		var out []ref
		p := point(i, e)
		// The slack covers p-q rounding down onto gapTol across a cell edge.
		nearBuf = endGrid.query(p, gapTol+1e-9, nearBuf)
		for _, id := range nearBuf {
			j, f := id/2, End(id%2+1)
			if j == i || !overlaps(i, j) {
				continue
			}
			q := point(j, f)
			if math.Hypot(p[0]-q[0], p[1]-q[1]) <= gapTol {
				out = append(out, ref{j, f})
			}
		}
		return out
	}

	state := make([][2]endState, n)
	// welds are the ends a corner or a run pulls together: end endB of wall b
	// moves onto end endA of wall a, with a < b.
	var welds []corner
	weld := func(x, y ref) {
		if x.wall > y.wall {
			x, y = y, x
		}
		welds = append(welds, corner{a: x.wall, b: y.wall, endA: x.end, endB: y.end})
	}
	crowded := make([][2][]ref, n)
	run := make([][2][2]ref, n) // the run each endRunT end stands on
	// runT reports whether end r and others are three unclaimed ends at one
	// point, all within gapTol of each other, two of them in line, and marks
	// them so.
	runT := func(r ref, others []ref) bool {
		members := append([]ref{r}, others...)
		if len(members) != 3 || slices.ContainsFunc(others, func(o ref) bool {
			return len(near(o.wall, o.end)) != 2 || state[o.wall][o.end.index()] != endOpen
		}) {
			return false
		}
		if p, q := point(others[0].wall, others[0].end), point(others[1].wall, others[1].end); math.Hypot(p[0]-q[0], p[1]-q[1]) > gapTol {
			return false
		}
		third := -1
		for k := range 3 {
			x, y := members[(k+1)%3], members[(k+2)%3]
			u, v := inward(x.wall, x.end), inward(y.wall, y.end)
			if u[0]*v[0]+u[1]*v[1] < -math.Cos(minJoinAngle) {
				if third >= 0 {
					return false
				}
				third = k
			}
		}
		if third < 0 {
			return false
		}
		t, x, y := members[third], members[(third+1)%3], members[(third+2)%3]
		if x.wall > y.wall {
			x, y = y, x
		}
		state[x.wall][x.end.index()], state[y.wall][y.end.index()] = endStraight, endStraight
		runs = append(runs, [2]int{x.wall, y.wall})
		weld(x, y)
		state[t.wall][t.end.index()] = endRunT
		run[t.wall][t.end.index()] = [2]ref{x, y}
		for _, m := range members {
			crowded[m.wall][m.end.index()] = slices.DeleteFunc(slices.Clone(members), func(o ref) bool { return o == m })
		}
		return true
	}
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
			case runT(ref{i, e}, others):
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
					runs = append(runs, [2]int{i, o.wall})
					weld(ref{i, e}, o)
				case dot <= math.Cos(minJoinAngle):
					state[i][e.index()], state[o.wall][o.end.index()] = endCorner, endCorner
					if o.wall > i {
						corners = append(corners, corner{a: i, b: o.wall, endA: e, endB: o.end})
						welds = append(welds, corners[len(corners)-1])
					}
				}
			}
		}
	}
	// moveEnd moves end e of wall i to p; the wall's openings keep their
	// place along the wall.
	moveEnd := func(i int, e End, p [2]float64) {
		if e == EndA {
			snapped[i].Openings = keepOpenings(snapped[i], p)
		}
		snapped[i].Edge[e.index()] = p
	}
	// unweld puts end e of wall i back where it was drawn.
	unweld := func(i int, e End) {
		snapped[i].Edge[e.index()] = walls[i].Edge[e.index()]
		if e == EndA {
			snapped[i].Openings = walls[i].Openings
		}
	}
	// dropRun forgets the run of walls i and j.
	dropRun := func(i, j int) {
		if k := slices.IndexFunc(runs, func(r [2]int) bool { return r == [2]int{i, j} || r == [2]int{j, i} }); k >= 0 {
			runs = slices.Delete(runs, k, k+1)
		}
	}
	for _, c := range welds {
		moveEnd(c.b, c.endB, snapped[c.a].Edge[c.endA.index()])
	}
	// A weld may not turn a short wall: one that the welds at both its ends
	// would turn by more than minJoinAngle is too short for both, and its
	// welds are refused.
	for i := range walls {
		if !usable[i] || snapped[i].Edge == walls[i].Edge {
			continue
		}
		d, s := walls[i].Edge, snapped[i].Edge
		u := [2]float64{d[1][0] - d[0][0], d[1][1] - d[0][1]}
		v := [2]float64{s[1][0] - s[0][0], s[1][1] - s[0][1]}
		if u[0]*v[0]+u[1]*v[1] >= math.Cos(minJoinAngle)*math.Hypot(u[0], u[1])*math.Hypot(v[0], v[1]) {
			continue
		}
		for _, c := range welds {
			if c.b != i {
				continue
			}
			unweld(i, c.endB)
			state[c.a][c.endA.index()], state[c.b][c.endB.index()] = endRefused, endRefused
			corners = slices.DeleteFunc(corners, func(k corner) bool { return k == c })
			dropRun(c.a, c.b)
			checks = append(checks, PlanCheck{
				Kind: CheckUnjoined, Reason: "too_short",
				Walls: []string{walls[c.a].ID, walls[i].ID}, At: point(c.a, c.endA),
			})
		}
	}

	faces := make([][2]face, n)
	boxes := make([]faceBox, n)
	for i, w := range snapped {
		if usable[i] {
			l := math.Hypot(w.Edge[1][0]-w.Edge[0][0], w.Edge[1][1]-w.Edge[0][1])
			faces[i] = wallFaces(w.ID, w.Edge[0], w.Edge[1], w.Base, w.Height, totalThickness(w.Thickness, w.Layers), w.Side, wallSpan{l, 0, l})
			boxes[i] = boxOfFaces(faces[i])
		}
	}
	faceGrid := newNearGrid(wideCells)
	for i := range snapped {
		if usable[i] {
			faceGrid.add(i, boxes[i])
		}
	}

	// T ends: project onto the face of a wall the end lies on.
	for i := range walls {
		if !usable[i] {
			continue
		}
		for _, e := range [2]End{EndA, EndB} {
			if state[i][e.index()] == endRunT {
				r := run[i][e.index()]
				j, partner, p, ok := findRunT(snapped, faces, overlaps, i, e, r[0].wall, r[1].wall)
				if !ok {
					for _, m := range append(crowded[i][e.index()], ref{i, e}) {
						state[m.wall][m.end.index()] = endCrowded
					}
					continue
				}
				moveEnd(i, e, p)
				snapped[i].Joins = append(snapped[i].Joins, Join{End: e, Wall: walls[j].ID})
				state[i][e.index()] = endT
				if seams == nil {
					seams = map[[2]int]string{}
				}
				seams[[2]int{i, e.index()}] = walls[partner].ID
				continue
			}
			if state[i][e.index()] != endOpen {
				continue
			}
			if j, p, ok := findT(snapped, faces, boxes, faceGrid, usable, overlaps, i, e); ok {
				moveEnd(i, e, p)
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
					Walls: []string{w.ID}, At: point(i, e), Gap: openEndGap(walls, faces, boxes, faceGrid, usable, overlaps, i, e),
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
	return snapped, corners, checks, seams, runs
}

// findRunT finds the face of run wall x or y that end e of wall i, standing
// inside or on the run's body, runs away from, and the end trimmed onto it
// along the wall's own axis. Of the two, it takes the wall that holds the
// larger part of the partition's strip, the earlier on a tie; partner is the
// other.
func findRunT(walls []PlanWall, faces [][2]face, overlaps func(i, j int) bool, i int, e End, x, y int) (j, partner int, p [2]float64, ok bool) {
	it := walls[i]
	a, b := it.Edge[0], it.Edge[1]
	end, from := b, a
	if e == EndA {
		end, from = a, b
	}
	l := math.Hypot(b[0]-a[0], b[1]-a[1])
	in := [2]float64{(from[0] - end[0]) / l, (from[1] - end[1]) / l}
	best := -1.0
	for _, k := range [2]int{x, y} {
		if !overlaps(i, k) {
			continue
		}
		reach := totalThickness(walls[k].Thickness, walls[k].Layers) + gapTol
		for _, f := range faces[k] {
			d := f.depth(end)
			out := d // how far the end lies outside the face
			if f.measured {
				out = -d
			}
			n := f.outward()
			if out > gapTol || out < -reach || in[0]*n[0]+in[1]*n[1] <= 0 ||
				math.Abs(in[0]*f.frame.u[0]+in[1]*f.frame.u[1]) > math.Cos(minJoinAngle)+1e-12 {
				continue
			}
			s := d / (in[0]*f.frame.g[0] + in[1]*f.frame.g[1])
			q := [2]float64{end[0] - in[0]*s, end[1] - in[1]*s}
			edge := it.Edge
			edge[e.index()] = q
			st := joinStrip(it, trimmedWall{edge: edge}, Join{End: e}, f)
			if part := math.Min(st.hi, f.end) - math.Max(st.lo, f.start); part > best {
				best, j, p, ok = part, k, q, true
			}
		}
	}
	partner = x
	if j == x {
		partner = y
	}
	return j, partner, p, ok
}

// keepOpenings is w's openings measured from a, a new end A, so that they
// keep their place along w. An opening sits in its wall: when the move turns
// w, the opening turns with it. A run-T end can move by the run's
// thickness, more than the snap that may move an opening.
func keepOpenings(w PlanWall, a [2]float64) []Opening {
	if len(w.Openings) == 0 {
		return w.Openings
	}
	u := newWallFrame(w.Edge[0], w.Edge[1], w.Side).u
	shift := (a[0]-w.Edge[0][0])*u[0] + (a[1]-w.Edge[0][1])*u[1]
	ops := slices.Clone(w.Openings)
	for k := range ops {
		ops[k].Offset -= shift
	}
	return ops
}

// faceBox bounds a wall's two face segments in plan.
type faceBox struct{ minX, maxX, minY, maxY float64 }

// faceEnds are the ends of face f's segment in plan.
func faceEnds(f face) (a, b [2]float64) {
	at := func(s float64) [2]float64 {
		return [2]float64{f.origin[0] + f.frame.u[0]*s + f.frame.g[0]*f.offset, f.origin[1] + f.frame.u[1]*s + f.frame.g[1]*f.offset}
	}
	return at(f.start), at(f.end)
}

func boxOfFaces(fs [2]face) faceBox {
	b := faceBox{math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)}
	for _, f := range fs {
		p, q := faceEnds(f)
		for _, v := range [2][2]float64{p, q} {
			b.minX, b.maxX = math.Min(b.minX, v[0]), math.Max(b.maxX, v[0])
			b.minY, b.maxY = math.Min(b.minY, v[1]), math.Max(b.maxY, v[1])
		}
	}
	return b
}

// dist is the distance from p to the box, 0 inside it.
func (b faceBox) dist(p [2]float64) float64 {
	return math.Hypot(max(b.minX-p[0], 0, p[0]-b.maxX), max(b.minY-p[1], 0, p[1]-b.maxY))
}

// findT finds a face of another wall that end e of wall i lies on, with the
// end projected onto it along the wall's own axis.
func findT(walls []PlanWall, faces [][2]face, boxes []faceBox, grid *nearGrid, usable []bool, overlaps func(i, j int) bool, i int, e End) (int, [2]float64, bool) {
	it := walls[i]
	a, b := it.Edge[0], it.Edge[1]
	end, from := b, a
	if e == EndA {
		end, from = a, b
	}
	l := math.Hypot(b[0]-a[0], b[1]-a[1])
	in := [2]float64{(from[0] - end[0]) / l, (from[1] - end[1]) / l}
	// The end moves at most gapTol onto the face, so the face is that near.
	reach := gapTol + 1e-9
	for _, j := range grid.query(end, reach, nil) {
		if j == i || !usable[j] || boxes[j].dist(end) > reach || !overlaps(i, j) {
			continue
		}
		for _, f := range faces[j] {
			d := f.depth(end)
			n := f.outward()
			if math.Abs(d) > gapTol || in[0]*n[0]+in[1]*n[1] <= 0 ||
				math.Abs(in[0]*f.frame.u[0]+in[1]*f.frame.u[1]) > math.Cos(minJoinAngle)+1e-12 {
				continue
			}
			// Moving the end by s along -in changes depth by -s·(in·g); solve for depth 0.
			s := d / (in[0]*f.frame.g[0] + in[1]*f.frame.g[1])
			if math.Abs(s) > gapTol { // a figure moves by at most the snapped tolerance
				continue
			}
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
func openEndGap(walls []PlanWall, faces [][2]face, boxes []faceBox, grid *nearGrid, usable []bool, overlaps func(i, j int) bool, i int, e End) float64 {
	p := endPoint(walls[i].Edge, e)
	best := math.Inf(1)
	for _, j := range grid.query(p, openEndReach+1e-9, nil) {
		// The slack keeps a face whose box distance rounds above an equal best.
		if j == i || !usable[j] || boxes[j].dist(p) > math.Min(best, openEndReach)+1e-9 || !overlaps(i, j) {
			continue
		}
		for _, f := range faces[j] {
			a, b := faceEnds(f)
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

// trimFound trims and strips p's walls, as trimJoins and stripJoins do, with
// the found corners mitred. Each found join that cannot be built becomes an
// unjoined check and is dropped, and the walls are trimmed again; each round
// drops a join or puts a wall back to drawn, which nothing undoes, so it
// ends.
//   - A corner that cannot be mitred leaves corners, as mitreCorners finds.
//   - A refused T join leaves its wall's Joins, and its end goes back to
//     where drawn has it.
//   - A wall whose joins leave it no length drops its later corner, else its
//     last T join, as too_short.
//   - A wall that builds as drawn but not as joined (each of broken, which
//     the caller built as drawn, and each whose trim fails) drops the joins
//     at the ends they moved, or all its joins when none moved, as
//     opening_in_joint (too_much_mesh when the joins pass the mesh cap), and
//     goes back to drawn.
//
// It changes p.Walls, which must be the caller's own, and returns the
// corners and runs kept, the trims and strips, the errors left and the checks.
func trimFound(p Plan, failed map[string]bool, drawn []PlanWall, corners []corner, seams map[[2]int]string, runs [][2]int, broken []int) ([]corner, [][2]int, []trimmedWall, []strip, []error, []PlanCheck) {
	index := make(map[string]int, len(p.Walls))
	for i, w := range p.Walls {
		index[w.ID] = i
	}
	var checks []PlanCheck
	unjoined := func(reason string, a, b PlanWall, at [2]float64) {
		checks = append(checks, PlanCheck{Kind: CheckUnjoined, Reason: reason, Walls: []string{a.ID, b.ID}, At: at})
	}
	for {
		mitres, kept, refused := mitreCorners(p.Walls, corners)
		corners, checks = kept, append(checks, refused...)
		trims, joinErrs := trimJoins(p, failed, mitres)
		strips, stripErrs := stripJoins(p, failed, trims, seams)
		var errs []error
		dropT := map[int][]int{} // join indices to drop, by wall
		dropC := map[corner]bool{}
		unbuilt := map[int]bool{}
		// restored is whether a wall went back to drawn this round; the
		// trims of the walls joined to it then need doing again.
		restored := false
		// dropJoin drops join k of wall i; also, when set, is a third wall
		// the refusal is about.
		dropJoin := func(i, k int, reason, also string) {
			w := p.Walls[i]
			j := w.Joins[k]
			walls := []string{w.ID, j.Wall}
			if also != "" {
				walls = append(walls, also)
			}
			checks = append(checks, PlanCheck{Kind: CheckUnjoined, Reason: reason, Walls: walls, At: endPoint(w.Edge, j.End)})
			dropT[i] = append(dropT[i], k)
		}
		dropCorner := func(c corner, reason string) {
			if !dropC[c] {
				dropC[c] = true
				unjoined(reason, p.Walls[c.a], p.Walls[c.b], endPoint(p.Walls[c.a].Edge, c.endA))
			}
		}
		// unjoinWall reports whether it dropped a join.
		unjoinWall := func(i int, reason string) bool {
			unbuilt[i] = true
			w := &p.Walls[i]
			moved := func(e End) bool { return w.Edge[e.index()] != drawn[i].Edge[e.index()] }
			all := !moved(EndA) && !moved(EndB)
			at := func(e End) bool { return all || moved(e) }
			dropped := false
			for k, j := range w.Joins {
				if at(j.End) {
					dropJoin(i, k, reason, "")
					dropped = true
				}
			}
			for _, c := range corners {
				if c.a == i && at(c.endA) || c.b == i && at(c.endB) {
					dropCorner(c, reason)
					dropped = true
				}
			}
			// An end a run pulled onto its partner's end lists no join, so
			// the run is reported here.
			for _, e := range [2]End{EndA, EndB} {
				if !moved(e) {
					continue
				}
				q := w.Edge[e.index()]
				for k, r := range runs {
					j := r[0] + r[1] - i
					if r[0] != i && r[1] != i || q != p.Walls[j].Edge[0] && q != p.Walls[j].Edge[1] {
						continue
					}
					unjoined(reason, *w, p.Walls[j], q)
					runs = slices.Delete(runs, k, k+1) // rooms no longer join the two
					dropped = true
					break
				}
			}
			if w.Edge != drawn[i].Edge || !slices.Equal(w.Openings, drawn[i].Openings) {
				w.Edge, w.Openings, restored = drawn[i].Edge, drawn[i].Openings, true
			}
			return dropped
		}
		// dropLater drops wall i's later corner, else its last T join.
		dropLater := func(i int) {
			for _, c := range slices.Backward(corners) {
				if c.a == i || c.b == i {
					dropCorner(c, "too_short")
					return
				}
			}
			dropJoin(i, len(p.Walls[i].Joins)-1, "too_short", "")
		}
		for _, i := range broken {
			unjoinWall(i, "opening_in_joint")
		}
		broken = nil
		for _, err := range append(joinErrs, stripErrs...) {
			if je, ok := err.(*JoinError); ok {
				if i := index[je.Item]; !unbuilt[i] {
					dropJoin(i, je.Join, string(je.Reason), je.also)
				}
				continue
			}
			ie, ok := err.(*ItemError)
			if !ok {
				errs = append(errs, err)
				continue
			}
			i := index[ie.Item]
			// A wall the joins push past the mesh cap is built as drawn when
			// it fits as drawn; one that does not stays a plan-size refusal.
			reason := "opening_in_joint"
			if errors.Is(ie.Err, errTooMuchMesh) {
				reason = "too_much_mesh"
			}
			switch {
			case unbuilt[i]:
			case errors.Is(ie.Err, errNoLength):
				dropLater(i)
			// A trim fails only at an end a join moved or mitred, so
			// unjoinWall always drops one; if it ever drops none, the
			// error stands rather than vanish. No input is known to reach it.
			case buildPlanWall(drawn[i], func(string, Wall) {}) == nil && unjoinWall(i, reason):
			default:
				errs = append(errs, err)
			}
		}
		if len(dropT) == 0 && len(dropC) == 0 && !restored {
			return corners, runs, trims, strips, errs, checks
		}
		for i, ks := range dropT {
			w := &p.Walls[i]
			joins := slices.Clone(w.Joins)
			slices.Sort(ks)
			for _, k := range slices.Backward(slices.Compact(ks)) {
				e := joins[k].End.index()
				w.Edge[e] = drawn[i].Edge[e]
				if e == EndA.index() {
					w.Openings = drawn[i].Openings
				}
				joins = slices.Delete(joins, k, k+1)
			}
			w.Joins = joins
		}
		corners = slices.DeleteFunc(corners, func(c corner) bool { return dropC[c] })
	}
}
