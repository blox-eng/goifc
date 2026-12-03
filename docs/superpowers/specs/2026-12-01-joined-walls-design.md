# Joined walls: corners, rooms and plan checks from loose walls (#102, #103)

Status: approved 2026-12-02.

## Intent

A caller draws walls one segment at a time. Each segment is a wall item with
its own edge, side, thickness and height. Today the caller builds each wall
alone with `BuildWall`, so:

- where two walls meet at a corner, the bodies either overlap (both grow
  toward the corner) or leave a square notch (both grow away from it), and
  the volumes count the corner twice or not at all;
- nothing says which rooms the walls enclose, so a caller cannot price
  floors, ceilings or finishes per room;
- nothing says that a wall end is left open, that two walls overlap, or that
  an opening runs into a joint.

This change lets the caller hand all its walls to `BuildPlan` and get back the
walls joined at their corners and T-junctions, the rooms they enclose, and
the plan checks. It is the plan-level form of #102 (overlaps) and #103 (which
elements bound a room). The IFC forms of #102 and #103 stay open; they wait
for #93, #95 and #100.

## Rulings

- 2026-11-30: plan-level first. The IFC forms of #102 and #103 come after
  #93, #95 and #100. Decided by: owner.
- 2026-11-30: follow best practice, the way IfcOpenShell's Blender tool
  (Bonsai) does it. Decided by: owner.
- 2026-12-02: spec approved. Decided by: owner.
- 2026-12-03: a wall that starts where two walls run on in line joins
  them as a T, not a crowded corner. An editor that joins end to end
  makes that shape wherever a partition starts on an outer wall.
  Decided by: builder, under the best-practice ruling; reported to the
  owner.

## Goals, non-goals, anti-goals

Goals:

- Joins found from the walls' own geometry, every build, with nothing stored:
  corners (two ends meet) and T-junctions (an end stops on another wall's
  face).
- Corners built as mitres, so the core at a corner counts once, with no
  notch and no overlap. T-junctions built as the butts and covered strips
  that `Join` already builds.
- Rooms found as the closed areas the joined walls enclose, each with the
  walls that bound it and #175's `RoomQuantities`.
- Plan checks: an open wall end, two walls that overlap, an opening that runs
  into a joint, and a corner that cannot be built as a mitre.
- The same answer from `BuildPlan` and from the wasm build.

Non-goals:

- Writing `IfcRelConnectsPathElements` or `IfcRelSpaceBoundary` to a file.
  The joins are kept in the answer so that a later IFC writer can.
- Reading spaces or boundaries from an IFC file (the IFC form of #103).
- Clashes between anything other than wall items (the IFC form of #102).
- Joining room items, slabs or roofs to loose walls. With `FindJoins`, a
  wall that stops against a room item's wall gets `open_end`.
- Curved walls, and walls that are not vertical.
- Closing gaps wider than the tolerance. A gap is reported, never bridged.

Anti-goals (a failure even if it works):

- A model that built yesterday is refused today. A found join that cannot be
  built is a check, never a refusal.
- The same input gives a different answer: different IDs, order or figures.
  A caller compares figures to decide what to rewrite.
- An opening that moves. Offsets stay measured from end A of the stated
  edge.
- A room invented across a gap, or a room silently missing. An end that does
  not close is reported where the caller sees it.

## Constraints

- A caller's editor treats two ends within 2 mm as one point. It snaps
  T-junction ends to the other wall's face by hand, not exactly. Ends typed
  in or sent by an API have no snap at all.
- Wall height, thickness, side and base differ per wall. Thickness can come
  from layers. Walls of different thickness meet at corners and T-junctions.
- A model holds up to a few thousand walls. `BuildPlan`'s limits stay:
  10 000 items and 100 000 elements.
- A caller rebuilds the whole model on every write and compares the figures
  with the stored ones.

## Approaches

1. **`BuildPlan` finds the joins (picked).** A `Plan` flag asks `BuildPlan` to
   find every corner and T-junction among its wall items, build them, and
   find the rooms. One entry point for Go and wasm. The caller sends all
   walls in one plan.
2. **A separate `FindRooms` over walls built alone.** It returns rooms and
   checks and leaves the meshes as they are. Smaller, but the corners stay
   notched or overlapping, and the volumes stay wrong. It is not best
   practice.
3. **The caller turns each closed ring into a room item.** Corners mitre, but
   a room item has one thickness and one height, so mixed walls cannot close
   a room. The caller has to find the rings itself.

Best practice, as Bonsai shows it:

- Each wall has an axis. A meeting of two walls is a relation with the
  meeting point on each wall: at the start, at the end, or along the path
  (`IfcRelConnectsPathElements`, `ATSTART`/`ATEND`/`ATPATH`).
- Each wall's body is rebuilt from its relations: a mitre at an end-to-end
  meeting, a butt where an end meets a path.
- Spaces come from the union of the walls' plan footprints. Each hole in the
  union is one space.

Approach 1 follows it: joins as data, bodies from the joins, rooms as holes.

## Design

### Request

- `Plan.FindJoins bool`. When true, `BuildPlan` finds the joins among
  `Plan.Walls`. A wall item that states its own `Joins` while `FindJoins` is
  true is refused: one source of joins per plan.
- The wasm request gains `findJoins: true`. The schema says so.
- `FindJoins` touches wall items only. Room items, slabs and roofs build as
  today.

### Finding joins

- **Tolerance.** 2 mm, for every "same point" and "on the face" test of a
  found join. It is not a parameter. Explicit `Join`s keep their 1 mm check,
  so a plan without `FindJoins` gives exactly today's answer.
- **Snap.** A found join builds from one exact point. At a corner, the later
  wall item's end moves onto the earlier item's end point. At a T, the end
  is trimmed or extended onto the face, as an explicit `Join` does. The wall
  is then built and measured from the snapped edge, so the bodies meet with
  no hairline gap, and a figure moves by at most the 2 mm that was snapped.
  An opening keeps its offset from end A of the snapped edge.
- **Vertical overlap.** Two walls can join only when their height ranges
  `[Base, Base+Height]` overlap by more than the tolerance. So walls of two
  storeys, one above the other, never join.
- **Corner.** Two wall ends whose stated edge points lie within the
  tolerance, and whose axes meet at 15° to 165°. Two ends whose axes run
  on in one line (over 165°) meet as a straight run, with no mitre and no
  check.
  Three ends at one point where two run on in line: those two are a
  straight run, and the third joins the run as a T, its end trimmed back
  to the run's face. Any other point with three or more ends: no join for
  any of them, and a `crowded_corner` check.
- **T-junction.** An end that lies within the tolerance of a face plane of
  another wall, inside that wall's span, with the wall running away from the
  face. It is built as an explicit `Join` is today. A T end that also meets a
  corner takes the corner.
- **Order.** Joins are found in wall-item order and end order (A, then B), so
  the answer is the same for the same input.

### Building a corner

- The two measured faces meet at the shared point. The mitre plane passes
  through the meeting line of the two outer faces and the meeting line of the
  two inner faces, so walls of different thickness mitre correctly.
- Each layer of a layered wall is cut by the same plane.
- The cut runs the full height of both walls. Above the lower wall, the
  taller wall shows its mitred end.
- **A join that cannot be built** is left unbuilt: both ends stay square, as
  `BuildWall` builds them today, and an `unjoined` check gives the reason.
  The reasons are `sides_disagree` (one wall grows inward, the other
  outward), `too_sharp` (the mitre would run past `maxMitre`), `off_wall`
  and `joins_overlap` (as an explicit `Join` refuses), and
  `opening_in_joint` (an opening reaches into the part of a wall that the
  joint covers). So no found join can refuse the plan, and no opening is
  cut through a neighbour.

### Quantities

- On the (snapped) edge, as today: `Length`, `MeasuredGross`,
  `MeasuredNet`, the reveals and the measured floor line. The measured faces
  meet at the corner point.
- From the joined body: `OtherGross`, `OtherNet`, `OtherFloorLine`,
  `GrossVolume`, `NetVolume`, `MeasuredJoins` and `OtherJoins`. A corner core
  counts once.
- This is the same rule that room items follow today.

### Rooms

- Union the plan footprints of the joined walls (after the mitres), per
  group of walls connected by joins or by ends that run on in line (a
  straight run drawn in pieces). Each hole in a union is a room. So a
  basement and the floor above give separate rooms.
- A hole smaller than 0.1 m² is not a room. It is a `sliver` check (a gap
  between two walls that the tolerance did not close).
- `Built.Spaces []BuiltSpace`. Each `BuiltSpace` has:
  - `ID`: `s1`, `s2`, …, in the order of each ring's lowest-leftmost vertex;
  - `Walls`: the wall-item IDs whose faces bound the ring, in ring order;
  - `Outline`: the ring, counter-clockwise;
  - `Quantities RoomQuantities`, as in #175. `Area` and `Perimeter` come
    from the ring. `NetPerimeter` is the room-side floor lines of the bounding
    walls. `Volume` is `Area` × the lowest top of the bounding walls, less
    the highest base.
- A partition joined at both ends splits the hole, so it makes two rooms.
  A partition joined at one end shapes the ring, so its footprint comes off
  the area, as in Bonsai. A free-standing wall joins nothing, so it is a
  group of its own and does not change the room.
- `NetPerimeter` is `Perimeter` less the widths of the doors (`Sill` 0)
  in the wall faces that lie on the ring. A wall that bounds two rooms
  counts in each only along that room's ring.

### Checks

`Built.Checks []PlanCheck{Kind, Reason string, Walls []string, At [2]float64, Gap float64}`,
in the order they are found:

| Kind | When |
|---|---|
| `open_end` | A wall end joins nothing. `Gap` is the distance to the nearest other wall within 0.5 m, else 0. |
| `overlap` | Two joined bodies overlap in plan by more than 1 cm², or their outlines cross more than 2 mm from any corner, with overlapping heights. At most 1 000 are listed, in wall order; past them one more, with `Reason` `more_not_listed`, names the next pair and `At` its overlap, and the plan finds no rooms. |
| `unjoined` | A found join that cannot be built. `Reason` is one of `sides_disagree`, `too_sharp`, `off_wall`, `joins_overlap`, `too_shallow`, `not_on_face`, `opening_in_joint`, `too_short`, `too_many_joins`, `too_much_mesh`. |
| `crowded_corner` | Three or more wall ends meet at one point. |
| `sliver` | A hole in the union under 0.1 m². |
| `open_ring` | A room outline that does not close. Not expected. |

A check never refuses the plan. A refusal stays what it is today: invalid
input to one wall.

### Answer

- `Built.Walls` keeps today's IDs and order. A joined wall's element keeps
  the item's ID.
- `Built.Joins []FoundJoin{Wall string, End End, To string, At string}`,
  with `At` one of `start`, `end` or `path`. It names the same meeting
  that an `IfcRelConnectsPathElements` would.
- The wasm answer gains `spaces`, `joins` and `checks`. The schema closes
  them like `rooms`.

## Done when

- Two walls meeting at a right-angle corner, with both bodies inward: the
  bodies do not overlap, and the total volume equals the L footprint ×
  height.
- The same corner with both bodies outward: no notch, the same total.
- A partition whose end stops within 2 mm of a wall's inner face joins as a
  T, and both walls' strip figures match an explicit `Join`.
- Four walls closing a 4 × 3 m inside face, with bodies outward, give one
  space with `Area` 12 m², `Perimeter` 14 m and the four wall IDs.
- The same walls with one end 5 cm short give no space and one `open_end`
  check with `Gap` 0.05.
- Two storeys of the same plan give two spaces, not one.
- A door across a corner gives `unjoined` with `opening_in_joint`, the
  corner stays square, and the plan still builds.
- The same plan built twice gives identical answers, byte for byte, through
  wasm.
- A plan without `FindJoins` gives exactly today's answer.

## Left to the builder

- How to compute the footprint union and its holes, reusing `union2d.go`
  where it fits.
- Where to place the joint-zone test for `opening_in_joint`.
- The order of checks of the same kind.

## Calls made in this design

- Snap to the earlier item's point, and measure from the snapped edge. The
  other way, keeping figures on the drawn edge, leaves hairline gaps that
  break the room finder.
- An unbuildable join stays square with a check, never a refusal and never
  a cut through the neighbour.
- Found rooms take the partitions' footprints off the area, as Bonsai does.
  #175's gross area stays the rule for room items.

- The flag on `Plan` over a new function: one entry point, and the wasm
  build gets it for free.
- 2 mm tolerance, from the caller's own "same point" rule. Bonsai closes 3 cm
  gaps. A gap is reported here, never closed: a silent bridge would invent a
  room.
- Spaces, not room items: a found room has no thickness or height of its own,
  so it gets its own type and IDs.
