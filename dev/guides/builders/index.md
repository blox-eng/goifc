# Building geometry from numbers

The builders in `geometry` make walls, the walls of a room, and slabs from plain numbers: an edge or an outline in plan, a height, a thickness, and the openings. There is no IFC file. Each builder returns an `Element` (a closed mesh, ready for GLB), exact quantities computed from the numbers, and the face it was measured on, as data.

Use them when you know a building's dimensions but have no model: a sketch, a survey, or a form someone filled in.

## A wall with a door

```
edge := [2][2]float64{{0, 0}, {2.40, 0}}
door := geometry.Opening{Offset: 0.50, Sill: 0, Width: 0.80, Height: 2.00}
w, err := geometry.BuildWall(edge, 0, 2.60, 0.10, geometry.SideLeft, []geometry.Opening{door})
if err != nil {
    return err
}
q := w.Quantities
fmt.Printf("measured net %.2f m²\n", q.MeasuredNet) // 4.64
fmt.Printf("other net    %.2f m²\n", q.OtherNet)    // 4.64
fmt.Printf("net volume   %.3f m³\n", q.NetVolume)   // 0.464
```

This snippet is [`ExampleBuildWall`](https://pkg.go.dev/github.com/blox-eng/goifc/geometry#example-BuildWall), which the test suite runs.

The arguments, in order:

| Argument              | Meaning                                                                                                                                      |
| --------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `edge`                | The wall's measured face in plan, from a to b, in metres.                                                                                    |
| `base`                | The elevation of the wall's bottom. A storey is its `base`.                                                                                  |
| `height`, `thickness` | In metres, each at least 1 mm.                                                                                                               |
| `side`                | `SideLeft` measures the face on the left of a→b, and the wall grows to the right. `SideRight` is the mirror. As text, `"left"` or `"right"`. |
| `openings`            | Rectangles on the measured face: `Offset` along the edge from a, `Sill` up from the base, `Width`, `Height`.                                 |

## The quantities

| Quantity                              | Meaning                                                                                                                                                                                                         |
| ------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Length`, `Height`                    | The measured face.                                                                                                                                                                                              |
| `MeasuredGross`, `MeasuredNet`        | The measured face, before and after openings, in m².                                                                                                                                                            |
| `OtherGross`, `OtherNet`              | The opposite face. At a room corner it is longer or shorter than the measured face.                                                                                                                             |
| `MeasuredJoins`, `OtherJoins`         | The strips that [joined partitions](#walls-that-meet-mid-wall) cover on each face, in m². The net areas already exclude them.                                                                                   |
| `RevealPerimeter`                     | The opening edges, in m. A door (`Sill: 0`) has no bottom edge.                                                                                                                                                 |
| `MeasuredFloorLine`, `OtherFloorLine` | Each face along the wall's base, in m, less the doors (`Sill: 0`) and the [joined partitions](#walls-that-meet-mid-wall) that stand on that line. A window takes nothing off. Price skirting per metre from it. |
| `GrossVolume`, `NetVolume`            | In m³.                                                                                                                                                                                                          |
| `NicheBack`                           | The back panels of the niches, in m².                                                                                                                                                                           |

These quantities are exact: they come from the numbers, not from the mesh. The mesh agrees with them. Its volume is `NetVolume` within float32 rounding.

## Refusals

A misplaced opening is refused, not clipped. The builder checks every opening and returns all the refusals at once, joined with `errors.Join`. Each refusal is a `*PlacementError` that names the wall, the opening and the reason:

```
door := geometry.Opening{Offset: 2.00, Sill: 0, Width: 0.80, Height: 2.00}
_, err := geometry.BuildWall(edge, 0, 2.60, 0.10, geometry.SideLeft, []geometry.Opening{door})
fmt.Println(err) // wall 0 opening 0: too_wide

var pe *geometry.PlacementError
if errors.As(err, &pe) {
    fmt.Println("opening", pe.Opening, "is", pe.Reason) // opening 0 is too_wide
}
```

Each opening gets the first rule it breaks, checked in this order:

| Reason       | The opening                                                                                              |
| ------------ | -------------------------------------------------------------------------------------------------------- |
| `too_wide`   | reaches or passes an end of the measured face.                                                           |
| `above_wall` | reaches or passes the top of the wall.                                                                   |
| `overlaps`   | overlaps or touches an earlier opening.                                                                  |
| `in_corner`  | cuts into a room corner, where the opposite face stops short.                                            |
| `in_join`    | overlaps or touches the strip a [joined partition](#walls-that-meet-mid-wall) covers (`BuildPlan` only). |

"Touches" means closer than 1 mm. Wall thinner than that would not be wall.

Input that is not a placement problem, such as a negative height or a NaN, is a plain error. A refusal list never contains such an error.

## The walls of a room

`BuildRoomWalls` takes a closed outline instead of an edge. Wall `i` runs from `outline[i]` to `outline[i+1]`, and `openings[i]` holds wall `i`'s openings. Neighbouring walls meet on a mitre, so the core of each corner counts once, and each measured face stops at the outline's corner.

```
room := [][2]float64{{0, 0}, {2.40, 0}, {2.40, 1.80}, {0, 1.80}}
walls, err := geometry.BuildRoomWalls(room, 0, 2.60, 0.10, geometry.SideLeft, nil)
```

A counter-clockwise outline with `SideLeft` measures the inside of the room. Here the measured faces total 21.84 m², the outer faces 23.92 m², and the volume 2.288 m³. A refusal's `Wall` field says which wall it belongs to.

## Slabs

```
s, err := geometry.BuildSlab([][2]float64{{0, 0}, {5, 0}, {5, 4}, {0, 4}}, 0, 0.20)
// s.Quantities: Area 20 m², Perimeter 18 m, Volume 4 m³
```

The outline can wind either way. The top face is at `z`, and the slab extends down by the thickness.

### Slabs with holes

A stair or a shaft through a floor is a hole. `BuildSlabPolygon` takes a `Polygon2D` with an outer ring and any number of holes; `BuildSlabPolygonLayers` does the same for layers:

```
s, err := geometry.BuildSlabPolygon(geometry.Polygon2D{
    Outer: [][2]float64{{0, 0}, {10, 0}, {10, 8}, {0, 8}},
    Holes: [][][2]float64{{{2, 2}, {4.5, 2}, {4.5, 3.2}, {2, 3.2}}},
}, 3, 0.20)
// s.Quantities: Area 77 m², Perimeter 36 m, HolePerimeter 7.4 m, Volume 15.4 m³
```

`Area` is the floor less the holes, and `Perimeter` is the outer edge only. `HolePerimeter` is the length of every hole's edge, which is where the slab's edge forms go around the opening. Holes can wind either way. A slab with no holes builds exactly as `BuildSlab` does.

A hole that does not fit is refused, not clipped. Each refusal is a `*HoleError` that names the hole and the reason, and all of them come back at once, joined with `errors.Join`:

| Reason          | The hole                                              |
| --------------- | ----------------------------------------------------- |
| `outside`       | reaches or passes the outer edge, or lies outside it. |
| `overlaps`      | overlaps or touches another hole.                     |
| `self_crossing` | crosses itself.                                       |

"Touches" means closer than 1 mm. A slab takes at most 64 holes and 2,048 points in all. `BuildPlan` takes holes on its slabs, and the wasm build request takes a `holes` field on a slab; its refusals are `hole_outside`, `holes_overlap` and `hole_self_crossing`, with the item and the hole.

## Roofs

```
rect := [][2]float64{{0, 0}, {10, 0}, {10, 8}, {0, 8}}
roofs, err := geometry.BuildRoofLayers(rect, geometry.RoofSpec{Pitch: 30, Eaves: 3}, []float64{0.25})
// roofs[0].Quantities: PlanArea 80 m², SlopeArea 92.4 m², Ridge 2 m, Hip 24.4 m
```

`BuildRoofLayers` takes a plan outline, either winding, and a `RoofSpec`: the `Pitch` in degrees, the `Eaves` height of the outline, an `Overhang` in metres, and the `Gables`. Every edge slopes up and inward at the pitch, except the gable ends. Gables are stated per edge, by its index in the outline: a hip roof has none, a gable roof has the two end edges, and a mono-pitch roof has every edge but the low one. goifc never picks a ridge or a low edge.

Layers are given top first, like slabs, and each layer is a `Roof` with its own mesh and volume, measured normal to the slope. Each layer ends in vertical sides on the plumb line, the outline offset by the overhang. `Planes` lists one face per sloped plane of the top, in outline-edge order; sloped edges on one line, as a T-join leaves, are one plane, listed under the first of them. A point less than 0.1 mm off the line through its neighbours, between two sloped edges or two gables, is drafting noise: the roof drops it, and `PlanArea` and the planes are those of the straightened outline. The quantities are `SlopeArea`, `PlanArea`, `Volume`, and the 3D line lengths `Eaves`, `Ridge`, `Hip`, `Valley`, `Verge` and `Top`.

A roof the skeleton cannot build is a `*RoofError` with a `Reason` and the outline's edges. A gable that would leave a vertical step inside the roof is `roof_step`, naming the edge. `BuildPlan` takes roofs as `PlanRoof` items, named like slabs (`r1`, or `r1/0` and `r1/1` for layers), with `Thickness` or `Layers`, never both. To draw a roof in `WritePreviewSVG`, pass `geometry.Slab{Element: roof.Element}`.

## Niches

An opening with a `Depth` is a niche. It is cut from the measured face to that depth, and the opposite face stays whole. A niche needs a sill, and its depth must stay at least 1 mm inside the wall.

```
niche := geometry.Opening{Offset: 1.00, Sill: 1.20, Width: 0.40, Height: 0.60, Depth: 0.08}
```

In the 2.40 × 2.60 × 0.10 wall, this niche leaves `MeasuredNet` at 6.00 m², `OtherNet` at 6.24 m² (whole), and `NicheBack` at 0.24 m².

## Layers

A wall or slab is often several materials. `BuildWallLayers`, `BuildRoomWallLayers` and `BuildSlabLayers` take the layer thicknesses in metres, measured face first for walls and top first for slabs, and return one `Wall` or `Slab` per layer, in that order. The element's thickness is their sum.

```
layers := []float64{0.015, 0.175, 0.10} // plaster, brick, insulation
ws, err := geometry.BuildWallLayers(edge, 0, 2.50, layers, geometry.SideLeft, openings)
// ws[0] is the plaster, ws[2] the insulation
```

Each layer's quantities mean what they mean for a whole wall, for that layer alone. `MeasuredGross` and `MeasuredNet` are its face toward the measured side; `OtherGross` and `OtherNet` its face away from it. The layers' net volumes add up to the whole wall's.

- **Corners.** In a room each layer mitres at its own depth, so it reports its own length: at an outside corner the outer layer is longer than the inner one.
- **Openings** are checked once, on the whole wall, so a layered wall refuses exactly what the same single wall refuses, plus `layer_sliver` (below). A through opening cuts every layer, and each layer lists it in its own `Measured.Openings`.
- **Niches** cut the layers they pass through, are a niche in the layer where their back falls, and leave the rest whole. A back exactly on a layer boundary is the next layer's `NicheBack`. A back under 1 mm from a boundary is refused as `layer_sliver`.
- **`RevealPerimeter`** repeats in every layer an opening cuts; it does not add up across layers. For through openings, a layer's reveal area is `RevealPerimeter` × its thickness; in the layer where a niche ends, the niche's reveal is only as deep as the niche reaches into that layer.
- **`MeasuredFloorLine` and `OtherFloorLine`** belong to each layer's own faces: at a room corner each layer's opposite face has its own length. A joined partition comes off the face it meets: layer 0's measured face or the last layer's opposite face.

At a corner that is almost straight, a layer's face end can snap by under 0.1 mm, like the whole wall's mitre does, so its mesh and numbers agree.

## Preview

`WritePreviewSVG` draws built walls and slabs as a small SVG for a gallery card or a thumbnail. Pass the builders' results as they are; a layered wall is one `Wall` per layer.

```
var svg bytes.Buffer
detail, err := geometry.WritePreviewSVG(&svg, walls, []geometry.Slab{slab})
```

- **One view.** An isometric view from the south-west, from above, so every card looks the same way. The `viewBox` is in metres and the SVG has no `width` or `height`: size it with CSS.
- **No colours.** Each shape has one class: `top`, `left` (faces west), `right` (faces south) or `opening`, inside `<g class="goifc-preview">`.
- **Openings on the face you see.** A window or door draws on whichever face of its wall the viewer sees. A niche draws only on its own face.
- **Size.** Over 1 MiB, the preview draws each element as a box (its plan outline, raised from its lowest to its highest point) with no openings. `detail` is then `boxes`, and the root's `data-detail` says so. A preview still over 1 MiB is an error that names its size. A model of 2,000 layered elements draws exact at about 950 KB.
- **Safe to inline.** The SVG holds only fixed tags, classes and numbers, never text from the input.

```
.goifc-preview .top     { fill: #e8e6e1; }
.goifc-preview .left    { fill: #b9b5ad; }
.goifc-preview .right   { fill: #d3d0c9; }
.goifc-preview .opening { fill: #7fa7c9; }
@media (prefers-color-scheme: dark) {
  .goifc-preview .top     { fill: #4a4845; }
  .goifc-preview .left    { fill: #2e2d2b; }
  .goifc-preview .right   { fill: #3c3a37; }
  .goifc-preview .opening { fill: #3d5a73; }
}
```

## Walls that meet mid-wall

A partition whose end meets the face of another wall (a T) is declared in the partition's `Joins`, or found by `FindJoins` (below). `BuildPlan` builds the whole plan, cuts the end flush with the face and takes the strip it covers off that face's net area:

```
through := geometry.PlanWall{ID: "T", Edge: [2][2]float64{{0, 0}, {4, 0}},
    Height: 2.5, Thickness: 0.2, Side: geometry.SideLeft}
partition := geometry.PlanWall{ID: "P", Edge: [2][2]float64{{2, 3}, {2, 0}},
    Height: 2.5, Thickness: 0.1, Side: geometry.SideLeft,
    Joins: []geometry.Join{{End: geometry.EndB, Wall: "T"}}}
built, err := geometry.BuildPlan(geometry.Plan{Walls: []geometry.PlanWall{through, partition}})
```

The 0.1 m partition covers a 0.1 m by 2.5 m strip of the 4 m wall: 0.25 m². `MeasuredJoins` and `OtherJoins` hold the area taken off the measured and opposite faces, and `MeasuredNet` and `OtherNet` already exclude it: here `MeasuredNet` is 10 - 0.25 = 9.75 m². The partition stands on the floor line, so `MeasuredFloorLine` is 4 - 0.1 = 3.9 m. A partition whose base is above the wall's base covers area but leaves the floor line whole. `Wall` is a wall item's ID or a room wall's `"r1/2"`.

### Room quantities

`BuildPlan` also measures each room item's floor, in `Built.Rooms`, in plan order. `RoomQuantities` holds:

| Field          | Meaning                                                                                     |
| -------------- | ------------------------------------------------------------------------------------------- |
| `Area`         | m², the floor inside the walls, on the room side.                                           |
| `Perimeter`    | m, the floor's edge along the walls' room-side faces.                                       |
| `NetPerimeter` | m, the room-side floor lines: the perimeter less doors (`Sill == 0`) and joined partitions. |
| `Volume`       | m³, `Area` × the room's `Height`.                                                           |

The room is the inside of the outline. When the walls grow outward, the outline is the floor's edge. When they grow inward, the edge is their opposite face at the full wall depth, all layers included. A partition does not come off `Area`: draw two rooms for two rooms. With the 4 × 3 m room `R` (0.2 m walls, measured inside) and a 0.1 m partition joined across it to `R/0` and `R/2`, `R` reports 12 m², 14 m, and a `NetPerimeter` of 13.8 m.

An end within 1 mm of the face snaps onto it. The partition's openings keep their place in the world when its start snaps, so a door does not slide.

A join that cannot be built is refused with a `*JoinError` whose `Reason` is `unknown_wall`, `not_on_face`, `too_shallow` (the axes meet under 15 or over 165 degrees), `off_wall` or `joins_overlap`. An opening that falls in the strip a join removes is refused with a `*PlacementError` whose reason is `in_join`.

## Loose walls

Set `Plan.FindJoins` and `BuildPlan` finds where wall items meet, so you draw walls and state no `Joins`. Two ends within 1 cm of each other are one point, and an end within 1 cm of a wall's face lies on it, so a plan drawn by hand or rounded to the centimetre still closes. A gap over 1 cm stays an `open_end` check. Corners mitre. A wall that ends on another wall's face butts against it as a T-junction; a third wall that starts where two walls run on in line joins them as a T too. Ends that run on in a straight line are pulled together but list no join. Walls on different storeys (height ranges that overlap by 2 mm or less) join nothing, and walls of 2 mm or less are skipped. When a join moves a wall's start, its openings keep their place along the wall.

`Built.Joins` lists what was found. `Built.Spaces` lists the rooms the walls enclose: each is a hole in the footprints of a group of walls that join or run on in line, with the walls that bound it, its outline and `RoomQuantities`. A space's `Area` is net of the partitions standing in it that join its walls, `Perimeter` runs round them, and `Volume` is `Area` times the lowest wall top less the highest wall base. A free-standing partition, joined to no wall, is not taken off.

Anything that looks wrong comes back in `Built.Checks`. A check never makes `BuildPlan` fail, and a join that is found but cannot be built is a check. `BuildPlan` still refuses what it refuses without `FindJoins`: the plan-size limits, a bad or repeated item ID, and a wall or opening that cannot be built. With `FindJoins` it also refuses a wall item that states `Joins`.

| Kind             | Meaning                                                                                                                                                                                                                                                                         |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `open_end`       | A wall end meets no wall. `Gap` is the distance to the nearest wall within 0.5 m, else 0.                                                                                                                                                                                       |
| `overlap`        | Two walls cover more than 1 cm² of the same ground, or their outlines cross more than 2 mm from any corner, at overlapping heights. At most 1 001 are listed, in wall order; when there are more, the last listed has `Reason` `more_not_listed`, and the plan finds no spaces. |
| `unjoined`       | A found join that could not be built. `Reason` is `sides_disagree`, `too_sharp`, `off_wall`, `joins_overlap`, `too_shallow`, `not_on_face`, `opening_in_joint`, `too_short`, `too_many_joins` or `too_much_mesh` (the joined wall passes the mesh cap; it is built as drawn).   |
| `crowded_corner` | Three or more wall ends meet at one point.                                                                                                                                                                                                                                      |
| `sliver`         | A gap between walls under 0.1 m², too small to be a room.                                                                                                                                                                                                                       |
| `open_ring`      | A room outline that does not close. Not expected; report it.                                                                                                                                                                                                                    |

In the browser, send `"findJoins": true`; an answer with `ok: true` then carries `joins`, `spaces` and `checks`, each `[]` when empty. A refused answer carries only `goifcVersion`, `ok` and `errors`.

A door or window that reaches into a corner joint leaves that corner square, with an `unjoined` check whose reason is `opening_in_joint`. At an inner corner the two square ends then overlap, and that group finds no rooms ([#186](https://github.com/blox-eng/goifc/issues/186)). Keep openings out of the corner until it is fixed.
