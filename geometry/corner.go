package geometry

import "math"

// cornerError is why a found corner cannot be mitred: "sides_disagree" when
// one wall grows into the corner and the other away from it, "too_sharp"
// when the mitre point lies more than maxMitre thicknesses of the thinner
// wall from the corner, "opening_in_joint" when an opening reaches into the
// part the mitre cuts away.
type cornerError struct{ Reason string }

func (e *cornerError) Error() string { return "the corner cannot be mitred: " + e.Reason }

// mitreCorner mitres end endA of a against end endB of b, which meet at one
// point. The mitre line runs from that point, where the measured faces meet,
// to where the far faces' lines cross. Each span is in its wall's own u, with
// the far face's end moved onto that line: otherStart at end A, otherEnd at
// end B. The measured faces keep their length.
func mitreCorner(a, b PlanWall, endA, endB End) (spanA, spanB wallSpan, err error) {
	fa, fb := newWallFrame(a.Edge[0], a.Edge[1], a.Side), newWallFrame(b.Edge[0], b.Edge[1], b.Side)
	ta, tb := totalThickness(a.Thickness, a.Layers), totalThickness(b.Thickness, b.Layers)
	// da, db point from the corner into each wall.
	da, db := fa.u, fb.u
	if endA == EndB {
		da = [2]float64{-da[0], -da[1]}
	}
	if endB == EndB {
		db = [2]float64{-db[0], -db[1]}
	}
	// Each wall grows towards the other or away from it; both must agree.
	if (fa.g[0]*db[0]+fa.g[1]*db[1] > 0) != (fb.g[0]*da[0]+fb.g[1]*da[1] > 0) {
		return spanA, spanB, &cornerError{Reason: "sides_disagree"}
	}
	// Solve ta·ga + s·da = tb·gb + r·db for the far faces' crossing. The
	// drawn angle (15° to 165°) is tested before the ends snap, so a snap can
	// leave da and db in line: then the crossing is at infinity or undefined,
	// and the negated test refuses its NaN too.
	rhs := [2]float64{tb*fb.g[0] - ta*fa.g[0], tb*fb.g[1] - ta*fa.g[1]}
	det := cross2(db, da)
	s, r := cross2(db, rhs)/det, cross2(da, rhs)/det
	if limit := maxMitre * math.Min(ta, tb); !(math.Hypot(ta, s) <= limit) {
		return spanA, spanB, &cornerError{Reason: "too_sharp"}
	}
	return mitreSpan(a.Edge, endA, s), mitreSpan(b.Edge, endB, r), nil
}

// mitreSpan is the span of the wall on edge whose far face ends s into the
// wall from end e.
func mitreSpan(edge [2][2]float64, e End, s float64) wallSpan {
	l := math.Hypot(edge[1][0]-edge[0][0], edge[1][1]-edge[0][1])
	span := wallSpan{l, 0, l}
	if math.Abs(s) < gridSnap { // as roomMitres does: the mesh grid merges closer values
		return span
	}
	if e == EndA {
		span.otherStart = s
	} else {
		span.otherEnd = l - s
	}
	return span
}

// wallMitres are a wall's mitred ends: off is how far into the wall the far
// face ends, measured from each mitred end.
type wallMitres struct {
	on  [2]bool
	off [2]float64
}

func (m *wallMitres) set(e End, s wallSpan) {
	m.on[e.index()] = true
	if e == EndA {
		m.off[0] = s.otherStart
	} else {
		m.off[1] = s.length - s.otherEnd
	}
}

// apply moves span's far face ends to the mitres.
func (m wallMitres) apply(span wallSpan) wallSpan {
	if m.on[0] {
		span.otherStart = m.off[0]
	}
	if m.on[1] {
		span.otherEnd = span.length - m.off[1]
	}
	return span
}

// openingInMitre reports whether an opening of w reaches into the part of
// its far face that the mitre span cuts away, as checkOpenings would refuse
// it.
func openingInMitre(w PlanWall, span wallSpan) bool {
	t := totalThickness(w.Thickness, w.Layers)
	square := wallSpan{span.length, 0, span.length}
	for _, o := range w.Openings {
		// An opening outside the square wall is the wall's own refusal,
		// not this corner's.
		if outsideAtDepth(span, t, o) && !outsideAtDepth(square, t, o) {
			return true
		}
	}
	return false
}

// mitreCorners mitres each corner in order. It returns each wall's mitres,
// the corners it built, and an unjoined check for each corner it could not
// build, whose ends stay square: one that cannot be mitred, or that an
// opening reaches into.
func mitreCorners(walls []PlanWall, corners []corner) ([]wallMitres, []corner, []PlanCheck) {
	mitres := make([]wallMitres, len(walls))
	var (
		built  []corner
		checks []PlanCheck
	)
	for _, c := range corners {
		a, b := walls[c.a], walls[c.b]
		sa, sb, err := mitreCorner(a, b, c.endA, c.endB)
		if err == nil && (openingInMitre(a, sa) || openingInMitre(b, sb)) {
			err = &cornerError{Reason: "opening_in_joint"}
		}
		if err != nil {
			checks = append(checks, PlanCheck{
				Kind: CheckUnjoined, Reason: err.(*cornerError).Reason,
				Walls: []string{a.ID, b.ID}, At: endPoint(a.Edge, c.endA),
			})
			continue
		}
		mitres[c.a].set(c.endA, sa)
		mitres[c.b].set(c.endB, sb)
		built = append(built, c)
	}
	return mitres, built, checks
}
