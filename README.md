<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/goifc-mark-dark.svg">
  <img alt="goifc" src=".github/assets/goifc-mark.svg" width="76">
</picture>

# goifc

[![Go Reference](https://pkg.go.dev/badge/github.com/blox-eng/goifc.svg)](https://pkg.go.dev/github.com/blox-eng/goifc)
[![CI](https://github.com/blox-eng/goifc/actions/workflows/ci.yml/badge.svg)](https://github.com/blox-eng/goifc/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/blox-eng/goifc/branch/main/graph/badge.svg)](https://codecov.io/gh/blox-eng/goifc)
[![govulncheck](https://img.shields.io/badge/govulncheck-enforced-00ADD8.svg)](.github/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-black.svg)](LICENSE)

Read and build IFC in Go, on your server or in the browser. Fast, one static
binary, and every number says where it came from.

**[goifc.org](https://goifc.org)** ·
**[Documentation](https://docs.goifc.org/latest/)** ·
**[Discord](https://discord.gg/x8XSW8RD4s)** ·
**[API reference](https://pkg.go.dev/github.com/blox-eng/goifc)**

## Choose your setup

| You build | Use | Start here |
|---|---|---|
| A Go service, CLI or pipeline | The Go library | `go get github.com/blox-eng/goifc` and the [Go quickstart](#go) |
| A web page or editor | `goifc-read.wasm` and `goifc-build.wasm` in a Web Worker, from each [release](https://github.com/blox-eng/goifc/releases) | The [JS quickstart](#javascript) and [Running in the browser](https://docs.goifc.org/latest/guides/wasm/). An npm package is planned. |

## Quickstart

### Go

```go
package main

import (
	"bytes"
	"fmt"
	"os"

	ifc "github.com/blox-eng/goifc"
	"github.com/blox-eng/goifc/step"
)

func main() {
	src, err := os.ReadFile("model.ifc")
	if err != nil {
		panic(err)
	}
	f, err := step.ParseBytes(src)
	if err != nil {
		panic(err)
	}
	a, err := ifc.Assemble(f)
	if err != nil {
		panic(err)
	}
	for _, e := range a.Result.Elements {
		if e.Qto.Volume == nil {
			continue // no volume: goifc never invents a 0
		}
		fmt.Printf("%s\t%.3f m³\t(%s)\n", e.Name, *e.Qto.Volume, e.QuantitySource)
	}
	var glb bytes.Buffer
	a.Scene.WriteGLB(&glb) // proxy geometry for a viewer
}
```

The package is named `ifc`, not `goifc`: alias the import as above.
`ifc.BuildImport(f)` gives the same elements as a tree, with storeys, material
layers and floor plans. See [getting started](https://docs.goifc.org/latest/getting-started/).

### JavaScript

Download the files from a release, verify them as
[Running in the browser](https://docs.goifc.org/latest/guides/wasm/#get-the-files)
says, and serve them from one folder, here `/static/goifc/`:

```js
import { createReader } from "/static/goifc/goifc.js";

const reader = await createReader({ base: "/static/goifc/" });
const file = document.querySelector('input[type="file"]').files[0]; // or a Blob, ArrayBuffer or Uint8Array
const { answer, glb } = await reader.read(file);
```

`answer.nodes` holds the project, storeys and elements with their quantities,
and `glb` holds the meshes. `createBuilder` builds walls, rooms, slabs and
roofs from numbers, with no IFC. See [Running in the browser](https://docs.goifc.org/latest/guides/wasm/).

## Why goifc

- **One static binary.** Pure Go, no cgo, one dependency. It starts in 3 ms
  and installs as 3.3 MB. ([benchmarks](https://docs.goifc.org/latest/benchmarks/))
- **Fast on the whole job.** Parse, walk and tessellate run 2.7–4.1× faster
  than web-ifc on one core, on real models. ([benchmarks](https://docs.goifc.org/latest/benchmarks/))
- **Honest numbers.** Each quantity is tagged `qto` (authored), `geometry`
  (derived from the mesh: goifc subtracts no openings, though a mesh the file
  supplies may have them cut) or `none`, never a made-up `0`.
  ([quantities and provenance](https://docs.goifc.org/latest/concepts/quantities/))
- **Safe on files you do not trust.** Work budgets stop a small, hostile file
  from costing far more than its size in parsing, extraction, tessellation and
  storey plans, and a budget that runs out says so. Net areas, elevations and
  facades are not bounded yet, so neither is `BuildImport` as a whole.
  ([what is bounded](SECURITY.md#what-is-bounded))
- **Build without an IFC file.** Walls, rooms, slabs and roofs from numbers,
  with exact quantities and a refusal that names what is wrong.
  ([building from numbers](https://docs.goifc.org/latest/guides/builders/))

The 49 MB Schependomlaan housing model, one core, medians. Each tool does
the same job: no tool cuts openings.

| | goifc | web-ifc | IfcOpenShell |
|---|---|---|---|
| Parse + walk + tessellate | **0.68 s** | 2.5 s | 17.1 s |
| Peak memory | **398 MiB** | 627 MiB | 458 MiB |
| Install | **3.3 MB binary** | 24 MB | 230 MB |

goifc does not cut openings out of walls, and a few walls per model get a
looser bounding box than web-ifc's. The method and every table are in
[benchmarks](https://docs.goifc.org/latest/benchmarks/).

## What you get

- **Schemas:** IFC2X3 and IFC4 core entities, read by a STEP parser that takes
  any STEP file. ([the `step` package](https://docs.goifc.org/latest/step/))
- **Elements:** semantics, placements, units, materials and their layers,
  storeys. ([the pipeline](https://docs.goifc.org/latest/concepts/pipeline/))
- **Geometry:** proxy meshes, bounding boxes and GLB, for viewing, not for clash
  detection. ([local and world frames](https://docs.goifc.org/latest/concepts/frames/))
- **Sections and plans:** cut the model with any plane and get closed 2D rings.
  ([sections](https://docs.goifc.org/latest/guides/sections/),
  [storey plans](https://docs.goifc.org/latest/guides/storey-plans/))
- **Silhouettes:** an element's outline on any plane, and the area several
  outlines cover. ([measuring silhouettes](https://docs.goifc.org/latest/guides/measuring-silhouettes/))
- **Facades:** [`BuildFacings`](https://pkg.go.dev/github.com/blox-eng/goifc/geometry#BuildFacings)
  finds which side of each element faces outside, and `Scene.Elevations` draws
  each facade.
- **Quantities:** authored or derived, each tagged; a wall's net elevation area
  comes from `Scene.NetAreas`. ([quantities](https://docs.goifc.org/latest/concepts/quantities/))
- **Builders:** walls, rooms, slabs and roofs from numbers, in layers, with
  loose walls joined and their rooms found. ([builders](https://docs.goifc.org/latest/guides/builders/))
- **In the browser:** both WebAssembly files, with checksums and signed
  provenance. ([running in the browser](https://docs.goifc.org/latest/guides/wasm/))
- **Units:** SI metres everywhere. Files in other units are converted when read,
  and a file that states no length unit is read as metres.

What goifc does not do yet is listed in [limitations](https://docs.goifc.org/latest/limitations/).

## Used by

[Blox](https://bloxng.com) runs its IFC import on goifc. Using goifc in
production? Open an issue or say so on Discord, and we will add you here.

## Stability

goifc is pre-1.0: a minor version can break the Go API, so pin a version. The
serialization contracts hold steady even when the Go API does not. See the
[compatibility policy](https://docs.goifc.org/latest/compatibility/).

## Community and contributing

Issues and pull requests are welcome, and the
[open issues](https://github.com/blox-eng/goifc/issues) are the roadmap. Read
[CONTRIBUTING.md](CONTRIBUTING.md) first. If you work with a coding agent, it
reads [AGENTS.md](AGENTS.md). Questions go to [Discord](https://discord.gg/x8XSW8RD4s).

## Security

Report a vulnerability as [SECURITY.md](SECURITY.md) says, not in a public
issue. Its [what is bounded](SECURITY.md#what-is-bounded) section lists the
budgets on untrusted files and the passes that are not bounded yet.

## License

MIT. See [LICENSE](LICENSE).
