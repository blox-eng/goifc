# Find joins with a grid index (#189)

## Intent

`BuildPlan` with `FindJoins: true` compares each wall end with every other wall.
At 2,000 walls this adds about 95 ms on a loaded machine, and the cost grows with the square of the wall count.
An app that rebuilds each level on every edit, with no cache, must stay under 500 ms per edit.
The fix makes corner finding look only at nearby walls and gives exactly the same result.

## Goals

- `near()` (ends within `joinTol`), `findT` (an end onto a face within `joinTol`) and `openEndGap` (the nearest wall within `openEndReach`) check only walls near the point.
- The output is identical: the same snapped edges, `Joins`, corners, runs, seams and `Checks`, in the same order.
- At 2,000 walls, `FindJoins` adds well under 100 ms.

## Non-goals

- Room finding speed (500 closed rooms took 388 ms in the report). It gets its own issue if it matters.
- Any change to tolerances, to the API or to the output.
- A cache between builds.

## Anti-goals

- A result that differs from today's at the edge of a tolerance. The index only narrows candidates. The existing distance checks still decide.
- A new dependency.
- Memory that grows without bound on one long diagonal wall.

## Approaches

- **A. Uniform grid (picked by the owner).** Cells of `openEndReach` (0.5 m) map to wall ends and wall face boxes. A query visits only the cells around the point.
- B. Sort by x and sweep. This is simpler, but it degrades when many walls share an x range, such as long walls along y.
- C. Cheaper distance math only. It is 2–3× faster but still grows with the square of the wall count. Comparing squared distances can also change results at exactly the tolerance.

## Design

- A grid is a map from a cell `[2]int64` to wall indices. A cell is `floor(x / 0.5)`, clamped into the int64 range. Clamping merges far cells, which costs speed and never correctness.
- **End grid.** It holds each usable wall's two original end points. It is built once, before the end classification. `near(i, e)` takes the candidates from the 3×3 cells around the point, sorts them by (wall, end) and applies today's checks. The order of the result is the same as the old loop over `j`, then `EndA`, then `EndB`.
- **Face grid.** It holds each usable wall's snapped face box. It is built where `boxes` are built today. `findT` and `openEndGap` take the walls from the cells that their search radius covers (`joinTol + 1e-9` and `openEndReach + 1e-9`), sort them by index, and run today's loop body unchanged. `findT` keeps its first match, and `openEndGap` keeps its minimum and its pruning.
- **Wide walls.** A wall whose box covers more than 256 cells goes into a "wide" list instead of the cells. Every query merges that list into its candidates. Memory stays bounded, and the result stays correct.
- Each query returns a superset of the walls the old loop could match, so the old checks give the same answer.

## Proof

- Every existing geometry test passes unchanged.
- **Equality test.** The candidate source can be switched to "every wall" in tests. On generated plans (grids, loose walls, T ends, crowded corners, runs, walls near the tolerance, long diagonal walls, far-away coordinates), `findJoins` must give deeply equal results with both sources. The same check runs as a fuzz target.
- **`BenchmarkFindJoins`.** It runs 2,000 walls, joined in a grid and loose with open ends, with and without `FindJoins`. The PR quotes the before and after numbers.

## Left to the builder

- Names, and where the grid type lives (`find_joins.go` or a small new file).
- The 256-cell limit can move if the benchmark shows a better value.

## Release

`fix(geometry): …` releases as v0.25.1 when it merges.
