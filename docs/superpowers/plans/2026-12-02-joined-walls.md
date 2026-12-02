# Joined walls, found rooms and plan checks (#102, #103): plan

Spec: docs/superpowers/specs/2026-12-01-joined-walls-design.md
Spec approved: 2026-12-02
Test command: make test
Plan approved: 2026-12-02 by owner (subagent-driven)
Next: builder:build

> **For agentic workers:** REQUIRED SUB-SKILL: use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to run this plan task by task.

**Goal:** `BuildPlan` with `FindJoins` joins loose wall items at corners and T-junctions, finds the rooms they enclose, and reports plan checks, all without refusing a plan that built before.

**Architecture:**
- **Finding joins.** A pass finds the joins on a copy of the plan's wall items and snaps their ends.
- **T-junctions** become ordinary `Join`s and run through today's `trimJoins` / `stripJoins` path.
- **Corners** set the far-face ends of each wall's `wallSpan`. They are built with the existing `wallLayers`.
- **A join that is refused** is dropped and turned into a check. The build then runs again without it.
- **Rooms** are the clockwise rings left when the touching wall footprints' shared edges cancel.

**Tech stack:** Go, stdlib only. Package `geometry`, `internal/wasmapi`, and the wasm schema.

## Global constraints

- The tolerance for found joins is 2 mm: `joinTol = 2e-3`. Explicit `Join`s keep `minDim` (1 mm).
- Vertical overlap: the height ranges `[Base, Base+Height]` overlap by more than `joinTol`.
- A corner needs its axes to meet at 15° to 165° (`minJoinAngle`). Over 165° is a straight run: no join, no check.
- Room threshold: a hole under 0.1 m² is a `sliver`. `open_end.Gap` searches 0.5 m. `overlap` needs more than 1 cm² (1e-4 m²).
- A check never makes `BuildPlan` return an error. A plan without `FindJoins` gives a byte-identical answer to v0.24.1.
- Output order is deterministic: wall-item order, then end A before end B. Space IDs are `s1…` in the order of each ring's lowest-leftmost vertex (lowest y, then lowest x).
- Commits are signed Conventional Commits, gated by the private-name grep. Never use `--no-verify`. The repo is public: no product names, no names of people or machines, no paths.

## Files

- `geometry/find_joins.go` (create): finds corners, T ends, straight runs and crowded corners, and snaps ends. It also makes `open_end` and `crowded_corner` checks. Types `FoundJoin`, `PlanCheck` and the check kinds.
- `geometry/corner.go` (create): the mitre at one corner of two wall items. It sets the far-face span ends for each wall and refuses with `sides_disagree` or `too_sharp`.
- `geometry/spaces.go` (create): footprints of the built walls, `overlap` checks, joined groups, union rings, holes into `BuiltSpace`, and `sliver` checks.
- `geometry/plan.go` (change): `Plan.FindJoins`, `Built.Joins`, `Built.Spaces` and `Built.Checks`, and the wiring in `BuildPlan`.
- `geometry/join.go` (change): `trimJoins` / `stripJoins` let the caller learn which found join was refused, so that join can be dropped. Explicit joins behave as today.
- `geometry/find_joins_test.go`, `geometry/corner_test.go`, `geometry/spaces_test.go` (create): the tests of the three new files.
- `geometry/build_fuzz_test.go` (change): `FuzzFindJoins`.
- `internal/wasmapi/build.go`, `internal/wasmapi/build_test.go` (change): `findJoins` in, and `joins`, `spaces` and `checks` out.
- `wasm/goifc-contract.schema.json` (change): the new fields, closed like `rooms`.
- `CHANGELOG.md`, `README.md` (change): one Added line, and the plan section.

## Review focus

1. **A wall end that lies near two candidates at once** (another end, and a face). The rule: the corner wins over the T. Pinned in Task 1 (`TestFindJoinsCornerBeatsT`).
2. **A zero-length or very short wall after snapping** (an edge under 2 mm). Never join it, and never panic. Pinned in Task 1 (`TestFindJoinsTinyWall`).
3. **A model of the largest size.** 2000 walls must build in under 2 s, and pair search must not be O(n²) on every pass. Pinned in Task 4 (`TestOverlapManyWalls`, a 2000-wall grid).
4. **A refused join whose removal makes another join refused.** The retry loop must end. Pinned in Task 3 (`TestFoundJoinRetryEnds`).
5. **A layered wall at a corner.** Each layer must mitre, with no gap between layers. Pinned in Task 2 (`TestCornerLayered`).

---

## Task 1: find corners and T ends, and snap them

- **Files:** `geometry/find_joins.go`, `geometry/find_joins_test.go`, `geometry/plan.go`.
- **Interfaces:**
  - Produces `Plan.FindJoins bool` and `Built.Joins []FoundJoin`.
  - Produces `Built.Checks []PlanCheck`.
  - Produces `type FoundJoin struct{ Wall string; End End; To string; At string }`. `At` is `"start"`, `"end"` or `"path"`. A corner gives two entries, one per wall; a T gives one.
  - Produces `type PlanCheck struct{ Kind, Reason string; Walls []string; At [2]float64; Gap float64 }`.
  - Produces the kind constants `CheckOpenEnd = "open_end"`, `CheckOverlap = "overlap"`, `CheckUnjoined = "unjoined"`, `CheckCrowdedCorner = "crowded_corner"`, `CheckSliver = "sliver"`.
  - Produces `findJoins(walls []PlanWall) (snapped []PlanWall, corners []corner, checks []PlanCheck)`, with `type corner struct{ a, b int; endA, endB End }`.
  - T ends come back as `Joins` on the snapped copies. Each one's end lies exactly on the face.
- **Test first** (`find_joins_test.go`). All walls are 0.2 thick, 2.5 high, base 0, unless a test says otherwise.
  - `TestFindJoinsCorner`: `a` (0,0)→(4,0) and `b` (4,0.001)→(4,3). `Built.Joins` equals `[{a,EndB,b,"start"},{b,EndA,a,"end"}]`. After snapping, `b`'s edge starts at exactly (4,0).
  - `TestFindJoinsStraightRun`: (0,0)→(4,0) and (4,0)→(8,0). No joins, no checks.
  - `TestFindJoinsCrowded`: three walls end at (4,0). No joins, and one `crowded_corner` check with all three IDs and `At` (4,0).
  - `TestFindJoinsT`: through wall `w` (0,0)→(8,0) with `SideLeft`, so its far face is y = 0.2. Partition `p` (4,0.2015)→(4,3). Result: `p` has the join `{EndA, "w"}` and its edge starts at (4,0.2). The joins equal `[{p,EndA,w,"path"}]`.
  - `TestFindJoinsCornerBeatsT`: an end within 2 mm of both an end of `b` and a face of `b` gives a corner.
  - `TestFindJoinsOpenEnd`: `a` (0,0)→(4,0) and `b` (4.05,0)→(4.05,3). Four `open_end` checks. The checks at `a`'s B end and `b`'s A end have `Gap` 0.05 (±1e-12). The other two have `Gap` 0.
  - `TestFindJoinsStoreys`: the `TestFindJoinsCorner` pair, but `b` has base 2.5. No joins, and four `open_end` checks.
  - `TestFindJoinsTinyWall`: a 1 mm wall touching `a`'s end. No join to it, and no panic.
  - `TestFindJoinsExplicitRefused`: `FindJoins` with a wall that states `Joins`. The answer is an `*ItemError` for that wall: "joins are found; do not state them".
  - `TestFindJoinsOff`: the corner pair with `FindJoins` false. `Built.Joins` and `Built.Checks` are nil, and the walls are byte-equal to today's.
- **Run:** `go test ./geometry -run TestFindJoins -count=1`. Before: does not compile (`FindJoins` undefined). After: passes.
- **Do:**
  - Corner candidates are end pairs within `joinTol` whose heights overlap.
  - An end with more than one other end within `joinTol` is crowded.
  - A T candidate is an end that is not in a corner and lies within `joinTol` of a face plane of another height-overlapping wall, inside that face's span. Reuse `face.depth` and `wallFaces`.
  - Snap a corner by moving the later item's end onto the earlier item's end. Snap a T by projecting the end onto the face plane along the partition's own axis.
  - An open end gets `Gap` = the distance to the nearest other wall's end or face segment within 0.5 m, else 0.
  - In `BuildPlan`, when `FindJoins` is set: refuse stated `Joins`, then run `findJoins` before `buildPlanWall`, and build from the snapped copies. Corners are not built yet.
- **Done when:** the Run command passes, and `make test` passes.
- **Commit:** `feat(geometry): find where loose walls meet and snap their ends (#102, #103)`

## Task 2: corners build as mitres

- **Files:** `geometry/corner.go`, `geometry/corner_test.go`, `geometry/plan.go`.
- **Interfaces:**
  - Consumes `corner` and the snapped walls from Task 1.
  - Produces `mitreCorner(a, b PlanWall, endA, endB End) (spanA, spanB wallSpan, err error)`. `err` is a `*cornerError{Reason string}` with `Reason` `"sides_disagree"` or `"too_sharp"`.
  - The spans are in each wall's own `u`. Only `otherStart` or `otherEnd` moves, and `length` stays.
- **Test first** (`corner_test.go`). Walls are 0.2 thick and 2.5 high.
  - `TestCornerInward`: `a` (0,0)→(4,0) `SideLeft`, `b` (4,0)→(4,3) `SideLeft`, both bodies toward the inside. The sum of `NetVolume` is (4×3 − 3.8×2.8) × 2.5. `a`'s `MeasuredGross` is still 4 × 2.5. No two triangles of the two meshes overlap in plan (reuse the probe's same-plane overlap measure, or check `UnionArea2D` of the footprints against the sum of their areas).
  - `TestCornerOutward`: the same edges with `SideRight`. The sum of `NetVolume` is (4×0.2 + 3×0.2 + 0.2×0.2) × 2.5 = 1.44 × 2.5, corner square included. No notch: the union area of the footprints equals the sum.
  - `TestCornerUnequal`: `a` 0.367 thick, `b` 0.15 thick, inward. The far faces meet at (4−0.15, 0.367). The union of the footprints equals the L footprint.
  - `TestCornerLayered`: `a` and `b` with layers `[0.02, 0.2, 0.02]`. Each layer's footprints tile the L with no gap or overlap (union = sum = the L footprint).
  - `TestCornerSidesDisagree`: `a` `SideLeft`, `b` `SideRight` at the corner. The ends stay square, and there is one `unjoined` check with `Reason` `"sides_disagree"` and both IDs.
  - `TestCornerTooSharp`: axes at 16°, with the mitre past `maxMitre`. The result is `unjoined` / `too_sharp`, and the walls are square.
  - `TestCornerHeights`: `a` 2.5 high and `b` 3.0 high. Both mitre, and the plan builds.
- **Run:** `go test ./geometry -run TestCorner -count=1`. Before: the volume tests fail (square ends: overlap or notch), and the rest do not compile. After: passes.
- **Do:**
  - The mitre line passes through the shared measured point and the meeting point of the two far-face lines.
  - Each wall's far-face end moves to where that line crosses its far face. Layers interpolate along the same line, as `wallLayers` does for room mitres. Read `roomMitres` / `mitreAt` and generalise them to two thicknesses.
  - `sides_disagree`: the two growth vectors point to opposite sides of the corner's bisector.
  - Feed the corner spans into the wall's `trimmedWall`. Create one with `span{l,0,l}` when the wall has no T, so that a wall with a corner at A and a T at B gets both.
  - On a `cornerError`, drop the corner, keep the ends square, and add the `unjoined` check.
- **Done when:** the Run command passes, and `make test` passes.
- **Commit:** `feat(geometry): mitre the corners of loose walls, so a corner counts once (#102, #103)`

## Task 3: a found join that is refused becomes a check

- **Files:** `geometry/join.go`, `geometry/find_joins.go`, `geometry/find_joins_test.go`, `geometry/plan.go`.
- **Interfaces:**
  - Consumes the T `Joins` from Task 1 and the corners from Task 2.
  - Produces `unjoined` checks with `Reason` one of `"off_wall"`, `"joins_overlap"`, `"too_shallow"`, `"not_on_face"` or `"opening_in_joint"`.
- **Test first:**
  - `TestFoundTMatchesExplicit`: the fixture shape is a 0.367 m exterior wall `SideRight` from (0,0) to (12,0), plus a partition (6,0.367)→(6,5), 0.15 thick. Built once with `FindJoins`, and once with an explicit `Join{EndA,"x"}` and no `FindJoins`. Both walls' `WallQuantities` are equal.
  - `TestFoundJoinDoorInCorner`: the `TestCornerInward` pair, with a door on `a` at offset 3.9, width 0.9, sill 0. One `unjoined` check with `"opening_in_joint"`. The corner stays square, and the plan builds.
  - `TestFoundTDoorUnderPartition`: a door on the through wall where the partition lands. The result is `unjoined` / `opening_in_joint`. The partition keeps its drawn end, and the plan builds.
  - `TestFoundJoinsOverlap`: two partitions land on one face, 1 mm apart. The second gets `unjoined` / `joins_overlap`, and the first stays joined.
  - `TestFoundJoinRetryEnds`: twenty partitions packed on one face, each strip touching the next. `BuildPlan` returns with no error, and every refused join has a check.
- **Run:** `go test ./geometry -run 'TestFound' -count=1`. Before: `BuildPlan` returns `*JoinError`s and refuses. After: passes.
- **Do:**
  - Run the trim and strip steps over the found joins. When they return `*JoinError`s for found joins, drop those joins, add their checks, and run again. The loop ends because each round drops at least one join.
  - `opening_in_joint`: for a corner, an opening whose `[Offset, Offset+Width]` reaches past the far-face end of the mitred span. For a T, an opening on the through wall that overlaps the partition's strip in u. Test both before building, and drop the join.
- **Done when:** the Run command passes, and `make test` passes.
- **Commit:** `feat(geometry): report a wall join that cannot be built, and keep the plan building (#102, #103)`

## Task 4: overlapping walls are reported

- **Files:** `geometry/spaces.go`, `geometry/spaces_test.go`, `geometry/plan.go`.
- **Interfaces:**
  - Produces `footprint(it PlanWall, tw trimmedWall) [][2]float64`, a counter-clockwise convex polygon.
  - Produces `overlaps(walls []PlanWall, fps [][][2]float64) []PlanCheck`.
- **Test first:**
  - `TestOverlapCrossing`: two walls that cross like an X. One `overlap` check with both IDs. `At` is the centroid of the overlap.
  - `TestOverlapJoinedNone`: the `TestCornerInward` pair gives no `overlap`.
  - `TestOverlapStoreys`: the same X with one wall on the next storey gives no check.
  - `TestOverlapManyWalls`: a 2000-wall grid of joined rooms builds in under 2 s, with no `overlap`.
- **Run:** `go test ./geometry -run TestOverlap -count=1`. Before: does not compile. After: passes.
- **Do:**
  - Sort the footprints' boxes by min x, and sweep.
  - Clip pairs whose heights overlap with a convex clip (Sutherland–Hodgman). Report an area over 1e-4 m².
  - Run on every `FindJoins` build, after the joins.
- **Done when:** the Run command passes, and `make test` passes.
- **Commit:** `feat(geometry): report loose walls that overlap (#102)`

## Task 4b: a wall that starts where two walls run on in line joins them as a T

- **Files:** `geometry/find_joins.go`, `geometry/find_joins_test.go`.
- **Why:** an editor that joins end to end splits an outer wall where a partition starts. Three ends then meet at one point, two of them in line. Today that is a `crowded_corner`: no joins, overlapping bodies, no room. Bonsai treats it as a path join (`ATPATH`).
- **Test first:**
  - `TestFindJoinsSplitRunT`: outer walls `a` (0,0)→(6,0) and `b` (6,0)→(12,0), 0.367 thick, body toward +y. Partition `p` (6,0)→(6,5), 0.15 thick. Result: no `crowded_corner`; `p` gets the join `{EndA, a or b}` at path, with its end trimmed to y = 0.367; `a` and `b` stay a straight run (no join between them); no `overlap` check; `Built.Joins` has one `path` entry for `p`.
  - `TestFindJoinsSplitRunTOffSeam`: the same, but `p`'s strip (x 5.925 to 6.075) spans the seam between `a` and `b`. The plan builds, and `p` is joined to the wall that holds the larger part of its strip, or gets `unjoined` / `off_wall` if the strip leaves that wall's face. Either is accepted; the plan never refuses.
  - `TestFindJoinsFourWay`: four ends at one point (two crossing runs). The result is still `crowded_corner`.
  - `TestFindJoinsThreeNoRun`: three ends at one point, no two in line. The result is still `crowded_corner`.
- **Run:** `go test ./geometry -run 'TestFindJoinsSplitRun|TestFindJoinsFourWay|TestFindJoinsThreeNoRun' -count=1`. Before: `TestFindJoinsSplitRunT` gets `crowded_corner`. After: passes.
- **Do:**
  - In `findJoins`, at a point with exactly three ends where two run on in line (axes over 165°), make those two a straight run, and turn the third into a T candidate.
  - Its end lies on the run's measured line, so trim it along its own axis to the run face it runs away from. That is the same snap as a T, but over a distance up to the run's thickness, not `joinTol`.
  - Pick the through wall as the run wall whose face holds the partition's strip. Otherwise pick the earlier item. Let the existing refusal path turn a strip off the face into `unjoined`.
- **Done when:** the Run command passes, and `make test` passes.
- **Commit:** `feat(geometry): join a wall that starts where two walls run on in line (#102, #103)`

## Task 5: rooms found from the joined walls

- **Files:** `geometry/spaces.go`, `geometry/spaces_test.go`, `geometry/plan.go`.
- **Interfaces:**
  - Consumes `footprint`, the joins and the overlap checks.
  - Produces `Built.Spaces []BuiltSpace`, with `type BuiltSpace struct{ ID string; Walls []string; Outline [][2]float64; Quantities RoomQuantities }`.
- **Test first:**
  - `TestSpacesBox`: four walls with the inside face 4 × 3, bodies outward. One space `s1`: `Area` 12, `Perimeter` 14, `Walls` the four IDs in ring order starting at the lowest-leftmost vertex, `Outline` counter-clockwise, `Volume` 30. With a 0.9 door at sill 0, `NetPerimeter` is 13.1.
  - `TestSpacesGap`: the box with one end 5 cm short. No space, and the `open_end` checks of Task 1.
  - `TestSpacesSplit`: the box plus a partition joined at both ends at x = 2. Two spaces, `s1` (x < 2) and `s2`, each with its area net of the partition's footprint.
  - `TestSpacesDangling`: a partition joined at one end. One space, whose area is 12 less the partition's footprint.
  - `TestSpacesFreeWall`: a wall inside the box that joins nothing. One space of area 12.
  - `TestSpacesStoreys`: the box twice, at base 0 and base 2.5. Two spaces.
  - `TestSpacesSliver`: two parallel walls 5 mm apart, closed at both ends. A `sliver` check, and no space.
  - `TestSpacesOverlapGroup`: the box with one wall crossing another. No space for that group, and the `overlap` check.
  - `TestSpacesHeights`: walls of 2.5 and 3.0 high around one ring. `Volume` is `Area` × 2.5.
- **Run:** `go test ./geometry -run TestSpaces -count=1`. Before: does not compile. After: passes.
- **Do:**
  - Group walls by joins (union-find). Skip a group with an `overlap`.
  - Split every footprint edge at each footprint vertex that lies on it within `joinTol`, then drop each pair of opposite directed segments.
  - Link what is left into rings. At a vertex, take the most clockwise turn.
  - Clockwise rings are holes: reverse each to counter-clockwise for `Outline`, and drop one under 0.1 m² as a `sliver`.
  - `Walls` are the items whose footprint edges lie on the ring.
  - `NetPerimeter` = `Perimeter` less the widths of sill-0 openings whose wall's room-side face lies on the ring.
  - `Volume` = `Area` × (the lowest top of the bounding walls − the highest base).
- **Done when:** the Run command passes, and `make test` passes.
- **Commit:** `feat(geometry): find the rooms that loose walls enclose (#103)`

## Task 6: the wasm build carries joins, spaces and checks

- **Files:** `internal/wasmapi/build.go`, `internal/wasmapi/build_test.go`, `wasm/goifc-contract.schema.json`.
- **Interfaces:**
  - Request: `findJoins` (bool).
  - Answer: `joins: [{wall, end: "a"|"b", to, at}]`, `spaces: [{id, walls, outline, quantities: {area, perimeter, netPerimeter, volume}}]` and `checks: [{kind, reason, walls, at, gap}]`. All three use `omitempty`, so an answer without `findJoins` is unchanged.
- **Test first:**
  - `TestBuild_FindJoins`: the `TestSpacesBox` walls as JSON. The answer has one space with area 12 and eight joins.
  - `TestBuild_FindJoinsDeterministic`: the same request twice. The answers are byte-equal, and so are the GLBs.
  - `TestBuild_NoFindJoinsUnchanged`: today's `TestBuild_Rooms` request. The answer is byte-equal to a golden file taken before the change.
  - The schema test validates the new answer.
- **Run:** `go test ./internal/wasmapi -count=1 && make test-wasm`. Before: the new tests fail (unknown field `findJoins`). After: they pass.
- **Do:** Map the request and answer fields. Close each new object in the schema with `additionalProperties: false`, like `rooms`.
- **Done when:** the Run command passes, and `make test` passes.
- **Commit:** `feat(wasm): find wall joins, rooms and plan checks in the build (#102, #103)`

## Task 7: fuzz, docs, changelog

- **Files:** `geometry/build_fuzz_test.go`, `README.md`, `CHANGELOG.md`.
- **Test first:** `FuzzFindJoins`: 2 to 8 walls from fuzzed points snapped to a 0.25 m grid, with random sides and thicknesses. It asserts that:
  - `BuildPlan` with `FindJoins` returns no error for any input that builds without it;
  - two runs give equal `Built` values;
  - every space's `Area` is above 0.1;
  - every wall end is in a join or an `open_end` / `crowded_corner` / `unjoined` check.
  Seed it with each Task 1 to 5 shape.
- **Run:** `go test ./geometry -run FuzzFindJoins -fuzz FuzzFindJoins -fuzztime 5m`. Expected: no failure. Commit any finding as a seed, with its fix test-first.
- **Do:**
  - README plan section: "Loose walls" says how `FindJoins` finds joins, the 2 mm rule, the spaces and the checks table.
  - CHANGELOG, Unreleased/Added: "`BuildPlan` can join loose walls: corners mitre, T-junctions butt, the rooms they enclose come back with their area, perimeter and volume, and open ends, overlaps and joins it cannot build come back as checks (#102, #103)."
- **Done when:** the fuzz run is clean, and `make test` passes.
- **Commit:** `docs: describe joined walls, found rooms and plan checks (#102, #103)`

## Task 8: review

Run `builder:review` on the branch against `origin/main`, with the spec above and `make test`, plus a 5-minute `FuzzFindJoins` run. Fix each Critical or Important finding test-first. Then `builder:ship`.

## Spec coverage

| Spec line | Task |
|---|---|
| Joins found every build, nothing stored; 2 mm; vertical overlap | Task 1 |
| Corner: 15° to 165°; straight run; crowded corner | Task 1 |
| T-junction built as an explicit `Join` | Task 1, Task 3 (`TestFoundTMatchesExplicit`) |
| Snap: later item onto earlier; T trimmed onto the face | Task 1 |
| Mitre: unequal thickness, layers, full height | Task 2 |
| Unbuildable join → square ends + `unjoined` with a reason | Task 2, Task 3 |
| Quantities: measured face as today, far face and volume from the joined body | Task 2 |
| Rooms: holes per joined group, IDs, Walls, Outline, quantities, partitions, free wall, storeys | Task 5 |
| `sliver`, `overlap`, `open_end` with `Gap` | Task 5, Task 4, Task 1 |
| Done when: inward corner volume | Task 2 `TestCornerInward` |
| Done when: outward corner, no notch | Task 2 `TestCornerOutward` |
| Done when: T within 2 mm matches explicit | Task 3 `TestFoundTMatchesExplicit` |
| Done when: 4 × 3 box gives one space, 12 / 14 / four IDs | Task 5 `TestSpacesBox` |
| Done when: 5 cm short gives no space and `open_end` 0.05 | Task 1 `TestFindJoinsOpenEnd`, Task 5 `TestSpacesGap` |
| Done when: two storeys give two spaces | Task 5 `TestSpacesStoreys` |
| Done when: door across a corner | Task 3 `TestFoundJoinDoorInCorner` |
| Done when: byte-identical twice through wasm | Task 6 `TestBuild_FindJoinsDeterministic` |
| Done when: without `FindJoins`, today's answer | Task 1 `TestFindJoinsOff`, Task 6 `TestBuild_NoFindJoinsUnchanged` |
| Anti-goal: a model that built yesterday is refused | Task 3, Task 7 fuzz |
| Anti-goal: different answers for the same input | Task 6, Task 7 fuzz |
| Anti-goal: an opening moves | Task 1 (snap keeps offsets from end A), Task 3 |
| Anti-goal: a room across a gap, or a silent miss | Task 5 `TestSpacesGap`, `TestSpacesOverlapGroup` |
| Non-goal: room items not joined; `open_end` against them | Task 1 (`findJoins` sees wall items only) |

## Changes during build

- 2026-12-03, added Task 4b. Task 4 showed that three ends meeting with two in line are a crowded corner. An editor that joins end to end makes that shape wherever a partition starts on an outer wall, so no room would be found. Bonsai joins it as a path join.

## Lens findings

- Engineering: the retry loop could run once per join on a large model. No change, because each round drops at least one join, and `TestFoundJoinRetryEnds` pins that the loop ends. Task 4 pins the 2000-wall time.
- API: three new `Built` fields and one flag. No new entry point. The flag is off by default, so existing callers see nothing new.
- Design (the caller's reader): every check names its walls and a point, and says why. No check is a refusal.
