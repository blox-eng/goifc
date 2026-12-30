# Join wall ends within 1 cm

Approved by the owner on 2026-12-28.

## Intent

`BuildPlan` with `FindJoins: true` joins two wall ends, or an end and a face, only when they lie within 2 mm.
A plan drawn by hand, or with coordinates rounded to the centimetre, leaves gaps of a few millimetres.
Those gaps stay `open_end` checks, so the rooms the person meant are not found.
Joining within 1 cm closes those gaps and still reports a real gap.

## Goals

- A wall end within 1 cm of another wall's end joins as a corner, or as a straight run if the two walls are in line.
- An end within 1 cm of another wall's face joins as a T.
- Three ends within 1 cm of each other, two of them in line, join as a T onto that run.
- A gap over 1 cm stays an `open_end` check with its `Gap`.
- When a join moves end A of a wall, the wall's openings keep their place along the wall, measured from where the wall was drawn. An opening sits in its wall, so when a join turns the wall slightly, the opening turns with it; it moves sideways by at most the wall's own turn.

## Non-goals

- A setting for callers to choose the distance. Nobody asked for it, and it adds a field to both APIs.
- A change to rooms, storeys, overlaps, rings or the seam test. They keep 2 mm.
- A change to the Go API or the browser API.

## Anti-goals

- Doors and windows that slide along their wall by up to 1 cm when its end A snaps.
- A grid result that differs from the full search.

## Approaches

- **A. 1 cm for joining ends only (picked by the owner).** A new constant `gapTol = 1e-2` replaces `joinTol` only where the code decides whether two ends meet or an end meets a face.
- B. Move `joinTol` itself to 1 cm. Rings, rooms, the storey overlap and the seam test would then merge points 1 cm apart, which changes room outlines and areas the request did not touch.

## Design

- `geometry/find_joins.go` gets `gapTol = 1e-2`. It replaces `joinTol` in:
  - `near` and its end-grid reach;
  - the check in `runT` that the three ends lie close together;
  - `findT`: its depth, how far it moves the end, and its reach;
  - `findRunT`: how far outside the face an end may lie.
- Everything else keeps `joinTol` (2 mm): which walls are usable, the storey overlap, rings, room finding, the overlap check, the seam test in `join.go`, and `onFace`.
- Every move of end A keeps the wall's openings at their place along the wall, not only a T onto a run as today.
- A wall longer than 2 mm and shorter than 1 cm has both ends within 1 cm of the same neighbour's end. It now reports `crowded_corner`. The drawing is ambiguous there, so the check is honest.
- Ends move by up to 1 cm, so a wall's length and its quantities can change by up to 1 cm.

## Tests

- An end 3 mm short of a face joins as a T.
- An end 9 mm short of a face joins as a T.
- An end 11 mm short of a face stays `open_end` with `Gap` ≈ 0.011.
- An L with a 5 mm gap joins as a corner.
- An opening keeps its place along the wall when its wall's end A snaps by several millimetres.
- The existing test that the grid gives the same result as the full search runs unchanged.

## Docs and release

- `docs/guides/builders.md` says 1 cm where it describes joining ends.
- `CHANGELOG.md` gets an entry under `## Unreleased`. It ships as a `feat`, so the release is v0.26.0.

## Left to the builder

- The names of new tests and helpers.
- Whether the opening fix reuses the code path that keeps openings in place for a T onto a run.
