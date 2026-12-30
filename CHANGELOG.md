# Changelog

Notable changes to goifc. The API is unstable pre-1.0 — breaking changes land on
minor versions, as the README states. Releases before v0.2.0 predate this file.

<!-- Entries are written under "## Unreleased" by hand as part of each PR.
     Versions and tags are cut automatically by go-semantic-release from
     conventional commits on every green CI run on main; when a release
     happens, the release workflow publishes "## Unreleased" as its notes and
     commits nothing. The next PR runs `make promote`, which renames
     "## Unreleased" to that version's heading and inserts a fresh empty
     "## Unreleased" above it; CI fails every PR until it is done.

     Write the entry BELOW this comment, under the "## Unreleased" heading —
     never inside it. An entry added after the first "## Unreleased" the eye
     lands on ends up in here, invisible on the rendered page, which is how
     the v0.9.2 entry was lost until this commit. -->

## Unreleased

## v0.26.0 — 2026-12-30

### Added

- **Joined walls close gaps up to 1 cm.** `BuildPlan` with `FindJoins` now
  joins a wall end that lies within 1 cm of another wall's end or face, so a
  plan drawn by hand or rounded to the centimetre finds its rooms. Two walls
  drawn in line with a small gap are pulled together. A gap over 1 cm is still
  an `open_end` check with its `Gap`. When a join moves a wall's start, its
  openings keep their place along the wall.

## v0.25.1 — 2026-12-20

### Fixed

- **Joined walls on big levels.** `BuildPlan` with `FindJoins` now compares
  each wall end only with walls near it, not with every wall on the level,
  and finds the same joins and checks as before. On 2,000 walls it adds about
  40 ms instead of 315–546 ms (measured on a loaded machine). (#189)

## v0.25.0 — 2026-12-03

### Added

- **Joined walls.** `BuildPlan` can join loose walls: corners mitre, T-junctions butt, the rooms they enclose come back with their area, perimeter and volume, and open ends, overlaps and joins it cannot build come back as checks. (plan-level part of #102, #103)

## v0.24.1 — 2026-11-25

### Fixed

- **Roofs over imported outlines.** A roof over an outline with a point less
  than 0.1 mm off a straight edge, as a CAD import leaves, now has planes that
  cover it: the point counts as drafting noise, and `PlanArea` is the area of
  the straightened outline. (#169)
- **Roof meshes on their planes.** Every point of a roof's mesh now lies on
  its sloped planes within a few float32 steps; before, the mesh weld could
  move a point up to 0.37 mm off its plane at 75°. (#170)

## v0.24.0 — 2026-11-24

### Added

- **Price floors and ceilings per room.** A room in a plan reports its floor
  area, its floor perimeter gross and net of doors and joined partitions, and
  its volume: `Built.Rooms` (`Area`, `Perimeter`, `NetPerimeter`, `Volume`) in
  Go, `rooms` in the wasm answer and its schema.
  The area is the floor inside the walls, whichever way they grow. (#175)

## v0.23.0 — 2026-11-23

### Added

- **Price skirting per metre.** A wall built from numbers reports each face's
  length along its base, less the doors and the joined partitions that stand
  there: `MeasuredFloorLine` and `OtherFloorLine` in Go, `measuredFloorLine`
  and `otherFloorLine` in the wasm answer and its schema. Each layer reports
  its own pair. (#174)

### Changed

- After a release, the Release workflow opens the pull request that promotes
  `## Unreleased` and the goifc.org news line, and it merges itself once its
  checks pass. `make promote` stays as the fallback.
- The Release workflow runs only after CI on a push to `main`: a fork's pull
  request from a branch named `main` no longer starts it.

## v0.22.0 — 2026-11-21

### Added

- **Build pitched roofs in layers.** `BuildRoofLayers` takes an outline, a
  `RoofSpec` (pitch, gable edges, overhang, eaves height) and layer
  thicknesses, and reports slope area, plan area, volume and the eaves, ridge,
  hip, valley, verge and top lengths; a roof it cannot build is a `*RoofError`
  (`pitch_out_of_range`, `gable_out_of_range`, `gable_repeated`,
  `no_sloped_edge`, `roof_step`, `gable_collinear`, `overhang_out_of_range`,
  `overhang_closes_outline`, `roof_too_complex`). `BuildPlan` builds roofs as
  `PlanRoof` items, and the wasm build request takes a `roofs` list, answers
  with each roof's quantities and planes, and refuses with the same codes (the
  error gains `edge` and `other`). (#161)

## v0.21.0 — 2026-11-19

### Added

- **Build slabs with holes (a stair or shaft through a floor).**
  `BuildSlabPolygon` and `BuildSlabPolygonLayers` take a `Polygon2D` with holes
  and report `HolePerimeter`; a hole that does not fit is a `*HoleError`.
  `BuildPlan` slabs take holes, and the wasm build request takes a `holes`
  field. (#162)

### Changed

- The wasm size check bans the `net`, `regexp` and template packages and limits
  growth per PR (51,200 B gzip, unless labelled `wasm-growth`), not a fixed size.

### Fixed

- An outline or profile with nearly collinear points could build a cap missing
  one point, leaving the mesh open: a slab or wall built from numbers, or an
  extruded solid read from an IFC file. The cap now keeps every point.

## v0.20.0 — 2026-11-16

### Added

- **Build walls that meet mid-wall (T-joins).**
  `BuildPlan` builds walls and rooms together, and a partition's `Joins` cut
  its end flush with another wall's face and take the strip it covers off
  that face's net area (`MeasuredJoins`, `OtherJoins`). The wasm build
  request takes `joins`, and the answer has `measuredJoins` and `otherJoins`. (#163)

### Changed

- Releases no longer open a changelog PR, which got no CI and never merged.
  After a release, run `make promote` in a PR of its own; CI fails until then. (#140)

## v0.19.0 — 2026-11-15

### Added

- **WebAssembly.** `goifc-build.wasm` builds walls, rooms and slabs from
  one JSON request and `goifc-read.wasm` reads IFC files up to 48 MiB in
  the browser, with a Web Worker API in `goifc.js` and the contract as JSON
  Schema. Each release attaches them with `SHA256SUMS` and signed build
  provenance.
- **Limit errors.** `geometry.ErrTooLarge` and `geometry.ErrNothingToDraw`
  let `errors.Is` tell a broken limit, or a preview with nothing to draw,
  from bad input. The messages stay the same.

## v0.18.0 — 2026-11-14

### Added

- **SVG preview.** `geometry.WritePreviewSVG` draws built walls and slabs as
  an isometric SVG from the south-west, with classes `top`, `left`, `right`
  and `opening` and no colours. Windows and doors show on the face you see.
  Over 1 MiB it draws each element as a box and says so in `data-detail` and
  the returned `Detail`.

## v0.17.0 — 2026-11-13

### Added

- **Layered builders.** `geometry.BuildWallLayers`, `BuildRoomWallLayers` and
  `BuildSlabLayers` take layer thicknesses (metres, measured face or top
  first) and return one `Wall` or `Slab` per layer, with quantities per layer.
  In a room each layer mitres at its own depth. Openings are checked once on
  the whole wall; a niche cuts the layers up to its depth, and a niche whose
  back would leave a layer under 1 mm is refused with the new
  `ReasonLayerSliver` (`layer_sliver`).
- **Units stated.** The README and package docs say goifc works in SI metres
  everywhere.

## v0.16.0 — 2026-11-12

### Added

- **Build walls, room walls and slabs from numbers, with no IFC.** (#91)
  `geometry.BuildWall`,
  `geometry.BuildRoomWalls` and `geometry.BuildSlab` return an `Element`
  that `WriteGLB` and `DerivedQuantities` take, the exact quantities, and the
  measured face as data (`Face`). A wall's quantities are gross and net area
  of both faces, the reveal perimeter, and gross and net volume. The mesh is a
  closed shell whose volume equals the net volume.
  - The measured face lies on the edge line; `SideLeft` and `SideRight` say
    which way the wall grows. A counter-clockwise room with `SideLeft`
    measures the interior. `Side` reads and writes as "left" and "right".
  - Walls of one closed outline join on mitres: the core at a corner counts
    once, and each measured face stops at the outline's corner.
  - A misplaced opening is refused, never clamped: `*PlacementError` names
    the wall, the opening and the reason (`too_wide`, `overlaps`,
    `above_wall`, `in_corner`). Every refusal returns at once, joined with
    `errors.Join`. An opening that only touches the wall top, a wall end or
    another opening is refused too.
  - Niches: an `Opening` with a `Depth` is cut from the measured face to
    that depth and leaves the opposite face whole, so a niche in a shower
    wall takes no tiles from the room behind it. `NicheBack` reports the
    area of the niches' back panels. A niche needs a sill.
  - Walls take a base elevation; a storey's elevation plus the wall's base
    offset is that number.
  - Not yet: walls that meet mid-wall (T-joins).
- `geometry.PolygonArea2D`, `PointInPolygon2D` and `Triangulate2D`.
- CI builds every package for `GOOS=js GOARCH=wasm`, so the builders keep
  running in a browser.

## v0.15.9 — 2026-11-11

### Fixed

- Storey plans test each element only against the storeys its height reaches
  (#141). Every element was tested against every storey, uncharged to the work
  budget, so a file of 50,000 storeys with one element each took 6.2 s.

## v0.15.8 — 2026-11-11

### Fixed

- Tessellation is back to v0.15.6 speed (#134). v0.15.7 cached every face's
  and profile's triangulation, and the cache cost more than the work it saved:
  1.4 to 2 times the CPU per `Build` on the corpus. Only loops of 64 points or
  more are cached now; a smaller loop is triangulated where it is named, and
  charged in full to each element that names it.

## v0.15.7 — 2026-11-10

### Fixed

- `Qto.Perimeter` from geometry is now the same on every run (#129). It summed
  its edges in map order, so its last digit changed between runs, and two
  imports of one file differed in up to 905 values across the corpus.
- A property set shared by many elements is now read once per `Extract`
  (#131). One set of 2,000 properties on 2,000 elements allocated 2.5 GiB.
  `Element.Psets` maps are now shared between elements with the same sets:
  do not change them. An element with a set of its own beside a type with
  many sets still needs its own copy of the type's sets; past 16 copied
  entries per instance in the file its sets are left out, with a warning.
  The corpus copies under 0.13 per instance.
- A quantity that two of a type's quantity sets both name now takes the value
  from the set last in name order (#131). It took a random one of the two.
- Storey plans no longer loop forever on two elements that name each other
  as parent, and climb a long parent chain once (#130). 100,000 nested
  elements took 30 s.
- Storey plans are bounded by a work budget of 16 per mesh vertex and
  triangle (#130). 1,000 columns through 1,000 storeys were cut a million
  times; past the budget, plans leave elements out and `Scene.Warnings` says
  how many. The corpus uses at most 1.34.
- A cut of one element made of many disjoint solids no longer nests every
  ring against every other (#130). 40,000 small solids took 39 s to cut. A
  grid over the rings' boxes now meets each ring with its neighbours only, so
  a hole among them is still a hole. Only rings that overlap in large numbers
  pass 2^24 units of nesting work; those are kept as outlines.
- `Build` has a work budget for the whole model, as well as for each element
  (#106). Thousands of elements sharing one expensive shape each spent up to
  a full element budget. Past 512 per file instance plus one element budget,
  elements are boxed, one box each; past twice that they are left out; one
  warning gives both counts. Which elements are boxed is settled in element
  order, so it is the same on every run. The corpus spends at most 30 per
  instance.
- A face or profile that many elements name is triangulated once per `Build`
  (#106). 2,000 elements whose breps share one 2,000-point face each clipped
  it again, and past the Build budget about half of them lost their geometry;
  now every one keeps its mesh. Each element is still charged the
  triangulation's cost against its own budget, so no mesh changes.

## v0.15.6 — 2026-11-10

### Fixed

- Finding an element's container, parent or type no longer scans the whole
  relation for each element (#126). Each element of an N-element relation
  scanned all N, so a storey holding 40,000 walls, or 10,000 walls of one
  type, took from 11 s to over a minute. Membership now comes from the
  inverse index.
- Finding each element's storey no longer reads a shared parent's references
  again for each element (#126). 80,000 walls aggregated into one assembly,
  each through a relation of its own, took 14 s to extract; each container is
  now found once per extract.
- A placement point or direction with an unset or non-numeric coordinate is
  no longer read (#126). Dropping the entry shifted the rest, so a location
  (1,$,5) placed at (1,5,0); it now places at the origin.
- A placement point with more than 3 coordinates is no longer read (#126). It
  was read in full for each element using it: 2,000 walls sharing one point
  of 2M coordinates allocated 30 GiB. Such a point now places at the origin,
  as the geometry package already treats it.

## v0.15.5 — 2026-11-09

### Fixed

- One crafted element can no longer make `Build` take minutes or tens of
  gigabytes. The per-element budget from v0.15.1 (#70) counted only input work,
  so three things escaped it: mapping a shape made of box fallbacks cloned it
  for free (an 88 KB file reached 96M triangles), emitted vertices and
  triangles cost nothing, and the box fallback walked shared subgraphs without
  limit (20 s and 20 GB for 2,000 wrappers over one shell). The budget now
  charges every item's output and every box walk, and a box walk stops past
  one budget. A face set's walk is charged by its points, not its triangles,
  so a face set too large to mesh still gets its box, up to about 8.4M points.
  A faceted brep that declines to mesh gets no box past about 600k faces. An
  element over budget still boxes what it can, then leaves the rest out with
  the "tessellation budget exceeded" warning. Reads that grew with a file's
  repeats, not its size, are bounded too: a point with more than three
  coordinates is not read, a face's inner bounds are not read and its bounds
  are charged each time a shell names it, a clip's boundary is charged on
  every clip, a composite curve that names one parent curve twice is declined,
  an arc trim of more than two selects is declined, and the plane angle unit
  is looked up once per file. The budget drops
  from 1<<26 to 1<<23 units: the heaviest corpus element stays 16 times inside
  it and the heaviest mapped shape 4 times inside its share (#108).

## v0.15.4 — 2026-11-07

### Fixed

- An element that falls back to its box no longer boxes an extruded solid's
  profile in the profile's own frame. The walk added the placed rings, then
  also the raw profile points, with no `Position` applied, so a solid that its
  placement moves or turns boxed too large: a thin diagonal strip turned onto
  the X axis boxed 10 units wide. The walk now stops at the solid once it adds
  its placed points (#110).

## v0.15.3 — 2026-10-05

### Fixed

- An opening whose representation joins a real solid with an item that fell
  back to its box is no longer taken as its footprint. `NetAreas` deducted the
  box as part of the void and elevations drew it as a hole the model does not
  have; the host is now untrusted and the opening is not drawn, as for an
  opening that is all box. Directly placed and mapped items are both covered.
  Openings made only of real solids are unchanged (#109).
- `DerivedQuantities` no longer reports a Volume for an element that joins a
  real solid with an item that fell back to its box. The box is wound against
  the solid, so the reported figure was the box's volume minus the solid's;
  it is now absent, as for an element that is all box (#109).

## v0.15.2 — 2026-10-05

### Fixed

- The Discord invite linked from the README, the docs and goifc.org no
  longer expires; the old one would have stopped working on 2026-10-29 (#85).
- A material that references its own parent (a layer set listing its own
  usage, a material list containing itself, a profile or constituent pointing
  back at its set) no longer overflows the stack in `model.Materials`. That
  was a fatal error `recover()` cannot catch, so one crafted file could take
  down the whole process. The cycle is skipped and the remaining materials are
  kept; output on well-formed files is unchanged (#104).

## v0.15.1 — 2026-10-04

### Added

- `Stats.Partial` counts elements that shipped a mesh with a representation
  item left out (an item that meshed to nothing and had nothing to box), so
  their bounds may be too small. Each one also gets a "partial geometry"
  warning in `Scene.Warnings`. Previously they shipped silently, tagged with
  their surviving items' source (#76).

### Fixed

- Tessellation work is bounded per element, including the shapes it maps:
  each mapped shape's cost is charged to every element that uses it, a mapped
  representation meshes on a share of the budget so a chain of them stays
  under two budgets, and the ear-clipper checks the budget at every candidate
  ear, not once per pass. A crafted file could stall an import: a 110 KB
  file naming one comb-shaped face 5,000 times took 77 s, and a single 1.6 MB
  face took 4 s. Past the budget the element's remaining items are boxed or,
  for mapped items, left out, with a warning; both files now finish in about
  half a second. The budget bounds work, not output size: #108 tracks the
  rest (#70).
- The box fallback computes each item's box once per `Build`, and a point
  list's bounds once: one element naming the same large item a thousand
  times took 18 s before. A profile whose solids reference it back no longer
  compounds the walk at every approximation step (5 s for 7 solids before,
  and gigabytes once the profile held a point). An element that names one
  representation item twice meshes it once (#70).
- The ear-clipper no longer ships a partial face. Repeated points,
  near-repeats at curve joins and zero-width spikes are dropped first, which
  completes extrusion caps that were missing area (33 elements of the
  IfcOpenHouse sample). A loop it cannot finish (one that touches itself,
  such as a keyhole or two lobes meeting at a point, or a bowtie) declines to
  the box instead of shipping the part it managed. Reading holes and pinched
  loops properly, with earcut, is tracked in #91 (#70).
- `NetAreas` and elevations no longer take an opening whose mesh is partial
  or over budget as its footprint (#76).

## v0.15.0 — 2026-09-30

### Breaking

- `step.Value`'s fields are methods: `v.Kind()`, `v.Str()`, `v.List()`,
  `v.Ref()`, `v.RefID()`, `v.Float()` (was `F`), `v.Int()` (was `I`) and
  `v.Bool()` (was `B`). The fix is source-only:

  | Before | After |
  |---|---|
  | `v.Kind`, `v.Str`, `v.List`, `v.Ref`, `v.RefID` | the same name, called |
  | `v.F`, `v.I`, `v.B` | `v.Float()`, `v.Int()`, `v.Bool()` |
  | `v.Ref == nil` | `v.Ref() == nil` |

  Rewrite `v.Ref == nil`, `v.List != nil` and a `v.Kind` passed to `fmt` by
  hand: they still compile once these are methods, and use a method value,
  which is never nil and prints as an address.
  A `Value` can no longer be built with a struct literal outside the package;
  values come from a parsed `File`.

  The reason is memory. A `Value` is now a 24-byte handle into slabs its `File`
  owns, where it was a 72-byte struct with three pointers, and the parse builds
  a few large allocations instead of one or more per value. Files of 2 MB and
  up are also parsed across all cores, with the serial parser as the fallback
  and the reference. On a 28 MB ArchiCAD export, parse time falls from ~0.55 s
  to ~0.05 s (~0.18 s on one core) and the heap it leaves from ~255 MiB to
  ~74 MiB. Every instance, value, inverse reference, warning,
  extracted element and mesh is byte-identical to before on the seven
  benchmark models.

### Changed

- `geometry.Build` meshes elements in parallel, and meshes a mapped
  representation once rather than once per `IfcMappedItem` that places it.
  Output is identical. On the Clinic Plumbing sample (3,703 placements of 384
  shapes) tessellation falls from ~1.1 s to ~0.12 s.

### Added

- A published benchmark against IfcOpenShell and web-ifc on seven models from
  0.1 to 56 MB, compared on the same job (no tool cuts openings) and the same
  cores. On one core goifc runs the whole job 2.7–4.1× faster than web-ifc
  with 1.1–5× less memory, parses about level with it, and trails on geometry:
  it cuts no openings, and a few walls per model get loose bounding boxes.
  Runners, raw results and the reproduce steps are in `parity/bench`; the
  tables are on the [benchmarks](https://docs.goifc.org/latest/benchmarks/)
  page.

- The project now has a [Discord](https://discord.gg/x8XSW8RD4s), linked from
  goifc.org, the docs footer and the README, for questions that are not issues.

## v0.14.0 — 2026-09-28

### Added

- `Facing.BackArea`: the gross area of an element's far side, the faces
  lying flat against `-Normal`. A layer behind the structure (insulation on
  a balcony parapet's inner face) is measured from it, where `FaceArea`
  names only the side the element presents. Leaning faces on the far side
  are joints (a mitre closing onto the next wall) and are not counted, so a
  mitred room's inner faces read shorter than its outer ones. A far side
  that is curved or battered (more than a tenth of it tilted 5–30° off flat)
  reads 0, unmeasured, rather than the flat part of it. A face covered by an
  abutting element is not subtracted.

## v0.13.1 — 2026-09-27

### Changed

- The documentation moved to <https://docs.goifc.org/latest/>. The old
  `blox-eng.github.io/goifc/` URLs redirect there once the custom domain is
  live. Every deploy now checks that the custom domain is still set at the
  `gh-pages` root and restores it if a deploy dropped it.
- goifc has a landing page at <https://goifc.org>, in `www/`.
- The landing page animates the goifc mark: a file read into one solid, and two
  measured parts out, whose quantities show where each number came from. The
  landing page, README and docs home now describe what goifc does rather than
  what it is not.

### Fixed

- The docs' canonical URLs, sitemap and `llms.txt` pointed at `/latest/dev/`,
  a prefix that does not exist. They now point at `/latest/`.
- A profile built from a composite curve dropped every segment that was not a
  polyline, so an arc became its chord and the extruded solid came out smaller
  than the element. This is why `duplex_a`'s two `IfcStairFlight` elements were
  9.9 mm short on Y (#53): each Revit stair nosing is a 10 mm `IfcTrimmedCurve`
  arc over an `IfcCircle`. Circular arcs are now tessellated on the
  circumscribed polygon, so they bound from above, with parameter trims read in
  the file's plane angle unit (new `model.PlaneAngleScale`). Any other segment
  declines the profile to a box, and that box now reaches the full extent of
  any circle or ellipse in it rather than only its centre. Gate 1 now contains
  331 of 331 elements, up from 329, and the known-violations allowlist is
  empty.
- A faceted brep or surface model with a face goifc could not read (an
  `IfcEdgeLoop` bound, a malformed point, a member that is not a face) was
  tessellated from the faces it could read and reported as `brep`. That partial
  mesh can be smaller than the element (#62). Any unreadable face, bound, point
  or shell now declines the whole item to its box. No shell in the public corpus
  is partly unreadable, so the fallback rate there is unchanged.

## v0.13.0 — 2026-09-25

### Added

- IFC4 tessellated bodies are tessellated: `IfcTriangulatedFaceSet`, its IFC4X3
  subtype `IfcTriangulatedIrregularNetwork`, and `IfcPolygonalFaceSet`. This is
  the body SketchUp, BlenderBIM and Revit's IFC4 Reference View export. Before,
  these elements did not even fall back to a box: the fallback only read
  `IfcCartesianPoint`, and a face set keeps its points in an
  `IfcCartesianPointList3D`, so the element came back with no triangles and a
  zero bounding box — a total under-report. On a SketchUp 2024 IFC4X3 export,
  every element with geometry went from vanished to meshed (0 of 10 to 10 of 10).
  No parity corpus model uses these entities, so the published coverage numbers
  do not move.

  `PnIndex` remapping is honoured, and only the points triangles reference reach
  the mesh, so an unused point in a shared list cannot inflate the bounds. The
  original IFC4 release's `NormalIndex`, which sits where `PnIndex` now does, is
  recognised and ignored rather than boxing the set. An index out of range, a
  referenced point without three coordinates, or a face that is not a polygon
  declines the whole set rather than meshing it in part, since a partial mesh
  would under-report; a declined set now falls back to a box over its point list
  instead of vanishing. A polygonal face keeps every loop vertex even where the
  ear-clipper gives up on a degenerate loop, so its bounds stay whole. Holes in
  `IfcIndexedPolygonalFaceWithVoids` are filled, which over-reports: the same
  trade-off the brep path already makes for inner face bounds.

  A triangulated irregular network's triangles flagged invisible (`-2` void,
  `-1` hole) are left out of the mesh, as the spec requires. A network whose
  every triangle is invisible yields no geometry rather than a box, since the
  spec excludes a void "without falling back on any other geometry".

## v0.12.1 — 2026-09-24

### Fixed

- A boolean clip whose second operand is an `IfcPolygonalBoundedHalfSpace` or
  `IfcBoxedHalfSpace` is now applied instead of the element degrading to a
  bounding box. The gate tested `IsA("IfcHalfSpaceSolid")`, and
  `step.Instance.IsA` matches the exact type keyword only — so the subtypes
  never passed, and the bounded-clipping path below the gate was unreachable.
  That is Revit's standard mitred wall/slab/beam join. On the public corpus the
  box-fallback rate goes from 1.9% to **0.0%** on `duplex_a` and from 2.4% to
  **0.0%** on `fzk_haus`, and `UnhandledItemTypes` no longer reports
  `IFCPOLYGONALBOUNDEDHALFSPACE`. The freed elements land as extrusions, since
  a clipped mesh keeps the source of its first operand.

  The bounded clip only applies when the boundary polygon is its own
  axis-aligned bounding box — a rectangle, which is what Revit exports. For any
  other shape, clipping against the AABB would remove more material than the
  real boolean does and under-report the element, so the clip declines and the
  element keeps the conservative box. The rectangle test compares the polygon's
  shoelace area with its AABB's area at a relative tolerance of 1e-12, computed
  relative to the first vertex: on a site-placed millimetre model the raw sum
  cancels coordinates near 1e6 and would misjudge the area.

## v0.12.0 — 2026-09-24

### Added

- `IfcFaceBasedSurfaceModel` is tessellated. It had no dispatch case, so every
  element built from one degraded to a bounding box; it was the largest entry in
  the measured gap list. `duplex_a` goes from a **32.1%** box-fallback rate to
  **1.9%** — 65 elements move from box to brep, and nothing else moves. The
  surface model shares its traversal with `IfcShellBasedSurfaceModel`: both are
  a set of face sets that `brepMesh` already tessellates.

## v0.11.1 — 2026-09-24

### Fixed

- A self-referencing or cyclic `IfcLocalPlacement.PlacementRelTo` chain no
  longer kills the process. Placement composition recursed with no cycle check
  and no depth bound, so `#12=IFCLOCALPLACEMENT(,#12);` overflowed the stack —
  a `fatal error`, not a panic, so `recover()` could not catch it. It was
  reachable from `goifc.Assemble` on arbitrary input, and every release through
  v0.11.0 is affected: upgrade if you import files you did not author.

  The chain walk now detects cycles and is capped at 1024 levels. Both are
  needed: IFC bounds placement depth nowhere, so a cap alone would have to be
  tight enough to truncate legal chains, and detection alone would still let a
  crafted acyclic chain of a million placements exhaust the stack. A cyclic or
  over-deep chain resolves to the identity for the part it cannot compose — the
  same answer a missing placement gives. Real buildings nest two to four deep,
  and at that depth the walk allocates nothing.

## v0.11.0 — 2026-09-23

### Added

- `geometry.UnhandledItemTypes` reports, per IFC entity type, how many
  representation items no tessellation path handles — the items that degrade to
  a bounding box. It answers "why is this element a box" and ranks which
  geometry gaps cost the most accuracy on real files. The count is
  occurrences, once per element that reaches the item, not distinct
  entities — it resolves through `IfcMappedItem` into the shared geometry it
  maps to, so a type's count can exceed the number of such entities in the
  file when several elements share one mapped representation. It also resolves
  through `IfcBooleanResult`/`IfcBooleanClippingResult` into their operands,
  because the wrapper itself is dispatched: without that, a boolean over an
  operand with no tessellation path at all produced a bounding box and no
  count, hiding the very gap the map exists to rank. A non-`DIFFERENCE`
  boolean is counted as itself, since there the unsupported thing is the
  operation rather than an operand. It reports the types that have no
  tessellation path at all, which is not every cause of a fallback: a
  dispatched path that is attempted and declines partway — an unbuildable
  profile, an unclosable shell — degrades to a box just the same, with nothing
  in this map to name it. Rank gaps from it knowing the counts are a lower
  bound, and that a type's absence is not evidence it never falls back.

## v0.10.0 — 2026-09-17

### Added

- `geometry.Polygon2D` — a hole-nested ring set in one plane's (u, v) frame,
  in metres: an outer ring and the voids inside it, implicitly closed. It is
  what `Element.SilhouetteOn` describes one step on — that method returns a
  FLAT `[]Loop` hole-nested by winding, which can hold several outer loops, so
  the conversion is one `Polygon2D` per outer loop. Winding decides nothing:
  the rings are filled even-odd, so an outline stored and read back still
  measures correctly.
- `geometry.PolygonsFromLoops(loops)` — that conversion: one `Polygon2D` per
  outer loop of one element's outline, each holding the loops nested directly
  inside it, decided by containment rather than winding. An island inside an
  opening is an outer again. It refuses loops it cannot nest honestly: too
  short, non-finite or enclosing nothing; crossing or running along each
  other; passing through each other at a corner; or touching at every point
  it could test.
- `geometry.UnionArea2D(polys)` — the area the polygons cover TOGETHER, with
  anything two of them share counted once and holes subtracted unless another
  polygon fills them. This is the question a facade asks: a cladding band in
  front of the wall behind it is one surface, and adding the two areas
  overstates it by the shared strip. Net area already deducts the union of a
  host's openings rather than their sum; this is that operation exported, for
  outlines the caller is holding rather than elements the library is holding.
- `geometry.UnionMeasure2D(polys)` — the same area plus the length of the
  union's boundary, from one walk of one boundary so the two cannot describe
  different shapes. The boundary includes a void the union still has and
  excludes a seam where two polygons merge, exactly as the shared area is
  counted once.

  Both return `ok == false` rather than a figure nobody can trust, and a caller
  must not substitute zero — zero is a measurement, this is the absence of one.
  They refuse when there are no polygons at all, when a ring has fewer than
  three points or encloses no area, when a coordinate is NaN or infinite, when
  two edges of one polygon cross or run along each other (a bow-tie, a ring
  doubling back over its own edge, a hole cutting through its outer ring),
  when the rings do not describe the surface they claim (a hole outside its
  outer ring, two holes overlapping), or when the union boundary did not
  close. Rings may touch at a point, because `Element.SilhouetteOn` emits such
  outlines.

  Both measure the same outline the same wherever the model sits. That is worth
  stating because `SilhouetteOn` projects WORLD coordinates and `ElevationPlane`
  has no origin to subtract them against, so a model on a national grid arrives
  at x≈4.6e5, y≈4.7e6 — the rings are recentred before measurement so neither
  the figure nor the refusal depends on it.

  The polygons must already be in ONE plane's frame; nothing here can detect a
  mismatch. Detail below the boundary walk's existing 1e-5 m weld is not detail
  it can see. See [measuring silhouettes](https://docs.goifc.org/latest/guides/measuring-silhouettes/).

## v0.9.3 — 2026-09-02

### Fixed

- `BuildFacings` no longer re-transforms the whole model into every 10 cm mid-height
  band. It built one occupancy grid per distinct band — 152 of them on private_a.ifc —
  and rasterized the model into each from scratch: 164,670 `worldPoints` calls for
  1,878 elements, 239M triangles transformed to cover 3.3M, **72x redundant**. World
  points are now computed once and shared, and the bands (which are independent) are
  classified on a bounded worker pool.

  **15.233s -> 2.139s (7.1x)** on private_a.ifc, with the classification bit-identical:
  digest `c0b435cfc8457ca5`, n=1519, on both sides — every field of every `Facing`,
  ids sorted, full float precision. The import pass as a whole goes 27.6s -> 13.7s.

  Concurrency is bounded rather than one goroutine per band, because a grid is the
  large allocation and the serial loop deliberately kept one live at a time. Measured
  rather than assumed: **peak heap went down**, 692.4 MB serial to 675.6 MB parallel,
  and total allocation fell 32%. The retained cache is 54.8 MB.

  The bound is on total cells in flight, not merely on the number of grids. A grid
  count alone is only a memory ceiling while every grid is small, and
  `occupancyMaxCells` permits a single band ~40M cells — so eight such bands at once
  would be roughly eight times anything the serial version could hold, on exactly the
  georeferenced, site-scale models that cap exists for. The worker pool is therefore
  sized against the largest band's grid so the aggregate never exceeds what one
  maximal grid was already allowed: **peak grid memory is no higher than before this
  change on any model**, and parallelism only decides how that fixed budget is split.

  Two ordering properties are load-bearing and now have tests: the cache is filled
  before the workers start, so it is read-only while shared (filling it lazily would
  be a data race whose writers compute identical values — invisible except under
  `-race`); and per-band results merge in sorted key order, never completion order,
  so a malformed file repeating a `GlobalId` across bands resolves the same way it
  always did.

## v0.9.2 — 2026-08-21

### Fixed

- An elevation outline left open by ONE short seam is now closed across it and drawn,
  instead of the element being discarded whole (#37). The boundary walk is exact in
  real arithmetic only; on float32-derived world coordinates it can classify a
  sub-edge inconsistently and leave the ring open, and the all-or-nothing verdict then
  threw away everything. On private_a that lost **45 exterior elements**, every one of them
  to a single open chain with a gap between 0.9 mm and 9.1 mm — in one case 56 segments
  of correct outline discarded for one 9.1 mm seam. 914 entities drawn before, 959
  after, 45 of them bridged.

  The repair is deliberately the narrowest thing that recovers that case: EXACTLY one
  vertex short by one and one long by one — two loose ends, so one open chain — and a
  gap of at most 10 mm. Several chains, a vertex unbalanced by more than one, or a
  longer gap is a torn outline rather than a seam that failed to weld, and is refused
  exactly as before.

  New `ElevationEntity.OutlineBridged` and `Element.SilhouetteBridgedOn` report it,
  and reporting is the point: a bridged outline is a drawing that is right and a
  measurement that is invented, because the bridging segment is area no face in the
  mesh accounts for. **Quantities are unaffected** — `unionMeasure2D`, and every other
  measurement path, still goes through `unionBoundary` and its unchanged strict gate.
  Total a facade with `Facing.FaceArea` or `NetAreas`, never by integrating an
  outline.

## v0.9.1 — 2026-08-21

### Fixed

- `Scene.Elevations` / `Scene.ElevationsWith` / `Scene.ElevationOn` no longer admit a
  host to the two sheets perpendicular to it (#28). The membership test was
  `dot(normal, plane.N) > 0` — anything not pointing away. A wall perpendicular to a
  sheet has a dot of zero in exact arithmetic and a hair above it once a real
  placement transform has been through the normal, so it was admitted; and because
  `SilhouetteOn` projects the whole solid, an edge-on wall admitted on a rounding
  error still drew its full thickness by height. On private_a that put 913 of 950 drawn
  hosts — and all 87 of 87 ETICS hosts — on two perpendicular sheets, with the
  secondary carrying 10-50% of the dominant sheet's area.

  Membership is now a bearing test against a documented threshold: both vectors are
  flattened to horizontal, renormalized, and compared against cos(45°) — the same
  quantity `Facing.Azimuth` bins by, which is the point, since the elevation
  membership test disagreeing with the engine's own orientation classifier is what
  #28 is. Against a four-sheet compass set an unambiguous host is now drawn exactly
  once; a host at a true 45° is genuinely diagonal and lands on both, a documented
  tie rather than an accident. On private_a: 914 of 914 drawn hosts on exactly one sheet,
  87 of 87 ETICS hosts on exactly one sheet.

  The threshold carries a documented `1e-12` tolerance, and it is not decoration.
  Normalizing the everyday diagonal `[1, 1, 0]` lands one ULP BELOW `cos(45°)`, so a
  bare `>=` rejects it on both sheets and deletes the wall from the drawing — exactly
  the failure the `>=` exists to prevent, reintroduced by rounding. 1e-12 clears one
  ULP by four orders of magnitude while costing ~8e-11 of a degree of angular slack.

  Flattening to horizontal is load-bearing rather than tidiness. A raw 3-D dot
  conflates "pointing the wrong way" with "tilted off vertical", so a wall leaning
  45° while squarely facing east has its dot dragged under the threshold by the Z
  term and is dropped from every sheet — which, measured on private_a, silently deleted
  45 exterior proxies from the drawing. A wall nobody draws is worse than a wall
  drawn twice, because nobody checks it.

  **Behaviour change worth reading before you upgrade.** 36 fewer hosts are drawn on
  private_a (950 → 914). Every one of them was previously drawn ONLY as an edge-on sliver
  on a perpendicular sheet: their own facade admits them, but `SilhouetteOn` returns
  an empty outline there, so they never appeared on the elevation they belong to.
  That empty face-on silhouette is a separate, pre-existing defect and is not
  addressed here. This release stops drawing the sliver; it does not yet draw the
  wall.

## v0.9.0 — 2026-08-19

### Added

- `Scene.ElevationsWith(f, r, planes, facings)` — `Scene.Elevations` over a
  classification the caller already holds. `BuildFacings` dominates the cost of
  drawing a facade set (on a ~1,900-element model, roughly 15s of a 17s call),
  and its result is worth more than the drawing: `Facing.FaceArea` binned by
  `Facing.Azimuth` is the sound way to total a facade, because summing the
  sheets is not — an element with two exposed sides is drawn on two
  perpendicular sheets, so per-sheet totals double-count it. A caller wanting
  both the drawings and the quantities previously had to classify the same scene
  twice. A nil or empty map is taken at face value, not as a request to build
  one: silently classifying there would restore the exact cost the call exists
  to avoid, invisibly, because the drawing would still look right.
- `ImportNode.OpeningDeduction` and `ImportNode.ProjectedGross` — the two halves
  `NetArea` is the difference of, on the import contract. `NetArea` alone cannot
  be aggregated: a host with no `IfcRelVoidsElement` is ABSENT from the
  reconciliation, so summing nets over a facade silently drops every solid wall.
  Netting a total means subtracting the DEDUCTION from the gross being totalled.
  `ProjectedGross` comes with it because both are measured on the host's winning
  projection axis, which foreshortens gross and deduction by the same factor — so
  a caller netting an unforeshortened gross (`Facing.FaceArea`) subtracts
  `OpeningDeduction * (FaceArea / ProjectedGross)`, not `OpeningDeduction` raw.
  Without `ProjectedGross` that bias is not merely uncorrected, it is invisible. Present exactly when `NetArea` is,
  so an untrusted host never publishes a zero deduction that would read as "this
  wall has no openings".
- `ImportNode.HasOpenings` — whether the element carries `IfcRelVoidsElement`
  openings at all. This is the fact the nil-able area fields cannot express:
  they are absent for two OPPOSITE reasons — the host has none, so its net
  equals its gross; or its reconciliation was refused, so its net is unknown.
  Reading absence as "no openings" reports a fully-glazed wall as solid;
  reading it as "unknown" drops every solid wall from a facade total. Always
  meaningful, so a plain bool rather than a third nil-able field.

## v0.8.1 — 2026-08-18

### Added

- `ImportNode.OpeningPerimeter` — the opening union's boundary length (m) on the
  import contract, so the measurement v0.8.0 added is actually reachable by
  consumers, which read `ImportNode` rather than `NetArea`. Present exactly when
  `NetArea` is: both are published from one trusted reconciliation, so a
  consumer can never read a confident perimeter beside an absent net.

## v0.8.0 — 2026-08-18

### Added

- `NetArea.OpeningPerimeter` — the boundary length, in metres, of the same
  opening union `OpeningDeduction` measures the area of. Facade trades bill
  reveals (the returns around a window or door) per linear metre, and the length
  they follow is the union's outline rather than the sum of the individual
  voids' perimeters: where two footprints merge, the seam between them is
  interior to the union, and it belongs to the outline no more than the shared
  area belongs to the deduction twice. It is `0` when the host is untrusted,
  exactly like `OpeningDeduction`, and both numbers come from one boundary walk
  so they can never describe different shapes. On a real ArchiCAD export it
  agrees to within 0.1 m with an independent per-void bounding-box measurement,
  and every host satisfies `perimeter² >= 4·pi·area`.

## v0.7.0 — 2026-08-17

### Changed

- `Assembled` gained an unexported field recording the `*step.File` it was
  built from, so `BuildImportFrom` can reject an assembly paired with a
  different file rather than silently joining data across models. **Breaking
  for unkeyed composite literals** — `Assembled{r, s}` no longer compiles;
  callers using keyed fields (`Assembled{Result: r, Scene: s}`) are
  unaffected.
- The projected-polygon union engine now reports a closed boundary or refuses
  the host outright, rather than silently returning the residual of an
  unclosed walk. `unionArea2D` and `unionBoundary` gained an `ok` result,
  `silhouetteRings` returns no rings instead of a wrong one, and `NetAreas`
  marks such a host untrusted with a reason — the mechanism it already had
  for exactly this. Fixes a defect where an unclosed boundary's area integral,
  taken about the world origin, returned the residual scaled by the model's
  distance from the origin rather than a slightly wrong number (a 0.58 m²
  panel 47 m out reported 30.69 m²).

### Added

- `(geometry.Element).SilhouetteOn(p)` — the projected-polygon union of the
  faces opposing `p.N`, as seen from the `+p.N` side, in `p`'s UV coordinates.
  Unlike `FootprintOn` it never falls back to a bounding box: a caller asking
  for a projection is asking a question a rectangle does not answer, so an
  absent outline is reported as absent.
- `geometry.ElevationPlane(dir)` — the vertical plane an elevation drawn along
  `dir` uses: world up stays up on the page, unlike `PlaneFromNormal`'s
  unspecified in-plane orientation. `ok` is false for a non-finite `dir` or one
  with no horizontal component (straight up or down is a plan, not an
  elevation).
- `geometry.ElevationView` / `ElevationEntity` — the orthographic facade view a
  plane projects: each entity's outline and punched-out openings in the
  plane's UV coordinates, plus its depth from the viewer. Membership is
  deliberately narrow — `ExposureExterior` only, outward normal facing the
  viewer — so a courtyard wall is excluded and a slab, roof or column (no
  dominant vertical face family, so no `Facing`) never appears. Outline area
  minus opening area reconciles with that host's `NetAreas` entry when both
  are measured on the same plane.
- `(*geometry.Scene).ElevationOn(f, r, p)` — projects the scene onto `p` and
  returns its elevation, classifying facings on every call.
- `(*geometry.Scene).Elevations(f, r, planes)` — one view per plane, classifying
  the scene's facings at most once (on the first valid plane) and sharing that
  work across the rest, since `BuildFacings` doesn't depend on the plane. An
  invalid plane yields its zero-value view in that position rather than being
  dropped, so the result stays index-aligned with `planes`.
- `ifc.BuildImportFrom(f, a)` — `BuildImport` split into its `Assemble` stage
  plus the import-contract assembly, so a caller that also wants the `Result`
  or `Scene` (for an elevation, a net-area check, a GLB) can reuse the
  tessellation `Assemble` already did instead of paying for it twice.
  `Assembled` must be paired with the same `*step.File` it was built from
  (checked by pointer identity) — `BuildImportFrom` rejects a mismatched pair
  rather than risk an `ExpressID` collision silently joining one model's data
  onto another's element.

## v0.6.0 — 2026-08-17

### Changed

- `geometry`: an opening now deducts its true projected silhouette from a
  host's net area, rather than its span. (#23)

## v0.5.0 — 2026-08-17

### Changed

- `geometry`: the silhouette is now computed as a true projected-polygon
  union, rather than approximated. (#22)

## v0.4.0 — 2026-08-17

### Changed

- `geometry`: net area now deducts the union of a host's opening footprints,
  rather than their sum — an opening overlapping another no longer gets
  double-deducted. (#20)

## v0.3.0 — 2026-08-17

### Added

- `geometry.Facing` — an element's outward direction in world space: the
  area-weighted dominant normal of its vertical faces, signed to point at the
  exposed side, with an `Exposure` and a `Confidence`.
- `geometry.Exposure` and its three values — `ExposureExterior` (the side
  reaches open air outside the building, and the only exposure that belongs on
  a compass elevation), `ExposureEnclosed` (a void the building encloses with
  nothing overhead: a courtyard, a lightwell — weather-exposed but on no
  elevation), `ExposureInterior` (no exposed side; an internal partition).
- `geometry.FacingOf(e)` — the facing of one element, or `ok == false` when it
  has no dominant vertical face family (a column, a slab, a degenerate mesh).
  With no neighbours both sides reach open air, so an element classified alone
  gets its axis, `ExposureExterior`, an ARBITRARY sign and low confidence.
- `geometry.BuildFacings(elems)` — classifies every element against the others,
  keyed by `GlobalID`. This is what lets the sign be decided at all; prefer it
  to `FacingOf` whenever the neighbours are available. Elements with no facade
  are absent from the map rather than present with a zero value.
- `(geometry.Facing).Azimuth(trueNorth)` — the compass bearing in degrees
  clockwise from `trueNorth`, in `[0, 360)`. Pass `model.TrueNorth(file)` for a
  real bearing, or `{0,1}` for a model-space one.
- `geometry.LayerAxis(e, ls)` — the world direction a layer stack runs along,
  from the first declared layer toward the last. Compare it against a
  `Facing.Normal` to learn whether the declared order already runs from the
  exposed face inward: a negative dot product means the first declared layer is
  the outermost. The library reports the direction; reordering is the
  consumer's decision.
- `model.TrueNorth(f)` — the model's north direction in world XY, unit length,
  off `IfcGeometricRepresentationContext` attribute 5. Absent, malformed and
  zero-length norths all yield `(0,1)`.

### Known limitations

- **Grid resolution is the failure mode.** The outward sign comes from a
  horizontal-slice occupancy grid at a fixed 10 cm cell, so a gap narrower than
  one cell seals and an element thinner than one cell vanishes. Rasterization
  is conservative — a cell the cross-section touches counts as occupied — so
  the failure leans toward sealing, which reads as `ExposureInterior` at low
  confidence rather than leaking open air into a room. A slice taken through a
  fully glazed storey with no modelled mullions finds no occupancy to enclose
  it and reports its walls freestanding, again at low confidence. Threshold on
  `Confidence`: below ~0.5 the sign is a guess, and in a quantity context a
  wrong bin is a wrong invoice.
- **`Facing.FaceArea` is the GROSS facade area of one side.** It is measured
  against the resolved `Normal` after the sign is known, so summing it over the
  elements binned to one elevation gives that elevation's area. Openings are
  not subtracted — for net quantities use `NetArea`. It is the only place this
  package reads triangle winding: a mesh wound inward throughout reports the
  element's inner face, equal on a plain wall and smaller on a stepped one.
- The sign is probed outward from the element's bounding-box **centre**, so an
  L-shaped or strongly curved element whose centre falls outside its own body
  degrades to low confidence.
- `BuildFacings` costs O(bands × elements), where a band is a distinct quantized
  element mid-height rather than a storey. Peak memory is one grid regardless of
  the band count, but the time is not bounded that way.

## v0.2.0 — 2026-08-13

### Breaking

- `geometry.LoopBelow` is renamed to `geometry.LoopSilhouette`. The constant's
  string value is UNCHANGED (`"below"`), so drawing data already on disk stays
  valid and renderers matching the literal need no change. The fix is source-only:
  rename the identifier at the call site.

  The old name described the only plane the package could cut — a horizontal one,
  always seen from above. Now that any plane can be cut, "below" is no longer
  what the role means, but it is still what the wire format says.

### Added

- `geometry.Plane` — a cutting plane as an origin plus an orthonormal
  right-handed basis (`U`, `V` span the plane; `N` is the normal).
- `geometry.HorizontalPlane(cutZ)` — the plane `Footprint` has always cut.
- `geometry.PlaneFromNormal(origin, n)` — derives a valid basis from a normal.
  `ok == true` guarantees `Valid()`. The in-plane orientation of `U` is
  deterministic but unspecified; build the `Plane` yourself if you need a
  particular one.
- `geometry.Plane.Valid()` — reports whether a basis is finite, orthonormal and
  right-handed. `SectionOn` and `FootprintOn` emit no rings for a plane that
  fails it, so a caller that hand-builds a basis can check up front and tell a
  bad basis apart from a plane that genuinely missed the mesh.
- `(geometry.Element).SectionOn(p)` — the closed cut rings where an element's
  mesh crosses `p`, in `p`'s UV coordinates. Cut rings only: it never falls back
  to a silhouette or a bounding box, so a caller building a section learns that
  the plane missed rather than receiving a fabricated outline.
- `geometry.FootprintOn(e, p)` — `Footprint` generalized to any plane, keeping
  the cut → silhouette → bounding-box fallback ladder.

### Changed

- `geometry.Footprint(e, cutZ)` keeps its signature and behaviour for every
  finite `cutZ`; it now delegates through `HorizontalPlane`. A non-finite `cutZ`
  yields nil, where it previously returned a ring built around NaN.

### Fixed

- `PlaneFromNormal` no longer reports success for a finite normal whose squared
  length overflows to infinity, which left an all-zero basis behind.
- The bounding-box fallback no longer emits NaN corners for an element whose
  bounds were never measured.

### Known limitations

- A plane that contains two edges of a solid while bisecting it yields no cut
  rings. A triangle contributes a crossing segment only when it has a vertex
  strictly above and one strictly below, so faces meeting the plane along an
  edge contribute nothing and the ring cannot close. Through `FootprintOn` this
  degrades further: the cut is returned tagged `LoopSilhouette` rather than
  `LoopCut`.
- For a non-closed mesh the silhouette depends on which way `N` points, and one
  of the two directions can fall through to the bounding-box fallback. For a
  closed solid the outline is invariant under flipping `N`.
