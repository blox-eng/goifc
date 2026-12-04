# README for open-source traction — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A README that wins Go and browser developers in one screen, stays short as goifc grows, and has written rules that CI enforces.

**Architecture:**
- The deep reference moves from the README to `docs/`.
- The README is rewritten in a fixed section order.
- `AGENTS.md` writes down the rules. `.github/scripts/readme-guard.sh` enforces the length and the order. `make readme-check` and a CI step run the guard.

**Tech Stack:** Markdown, MkDocs (`make docs`, strict), bash, GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-12-04-readme-oss-design.md`

## Global Constraints

- **Two readers, equally:** a Go developer who processes IFC on a server, and a browser developer.
- **Measured claims only:**
  - every number in the README links to its method;
  - "fastest" appears only next to a link to `docs/benchmarks.md`.
- **Code that runs:** every code block runs as written, and it comes from tested code:
  - the Go block from `example_test.go` (`ExampleAssemble`);
  - the JS block from `docs/guides/wasm.md` ("Read an IFC file"), which mirrors `wasm/test/goifc.test.mjs`.
- **Credit:** Blox, linked to `https://bloxng.com`, appears in "Used by" and nowhere else. No other private name, Blox issue number or app name appears.
- **Length:** the README is under 200 lines.
- **Fixed section order (level-2 headings):**
  1. `## Choose your setup`
  2. `## Quickstart`
  3. `## Why goifc`
  4. `## What you get`
  5. `## Used by`
  6. `## Stability`
  7. `## Community and contributing`
  8. `## Security`
  9. `## License`
- **#142 merges first.** The README names `Scene.Facings` and links `https://pkg.go.dev/github.com/blox-eng/goifc/geometry#Scene.Facings`. Rebase on main after #142 merges.
- **Commits:**
  - signed Conventional Commits, type `docs`, or `ci` for the workflow step;
  - the owner's private-name check runs before each commit;
  - never `--no-verify`.

## Review Focus

- **A reader who copies the JS quickstart** expects it to load from the release files. It must name where `goifc.js` and the `.wasm` files are served from, as the wasm guide does. Covered in Task 2, Step 3.
- **A Go reader who copies the quickstart** expects `go run` to work. Task 2, Step 4 compiles it in a scratch module.
- **A link from the README to the docs site** expects the moved "Loose walls" content to exist there. Task 1 runs `make docs`, which is strict.
- **A contributor who adds a section in the wrong place** expects the guard's error to name the rule and the fix. Task 3 tests the message.
- **A contributor's agent** expects `CLAUDE.md` and `AGENTS.md` to agree. `CLAUDE.md` is only `@AGENTS.md`. Task 3.

---

### Task 1: Move "Loose walls" into the builders guide

**Files:**
- Modify: `docs/guides/builders.md` (add `## Loose walls`, after "Walls that meet mid-wall" and its "Room quantities")
- Modify: `README.md` (the "Loose walls" section is cut in Task 2, not here)

- [ ] **Step 1: The check fails first.** Run `rg -n 'FindJoins' docs/guides/`. Expected: no match.
- [ ] **Step 2: Add the section.** Add `## Loose walls` to `docs/guides/builders.md`:
  - the README's "Loose walls" text and checks table, verbatim from `origin/main`;
  - the wasm line `"findJoins": true`;
  - a link to the open gap #186.
- [ ] **Step 3: Run the checks.**
  - `rg -n 'FindJoins' docs/guides/builders.md`. Expected: a match.
  - `make docs`. Expected: the build ends with no warning (strict).
- [ ] **Step 4: Commit:** `docs: document loose walls and their checks in the builders guide`

### Task 2: Rewrite the README

**Files:**
- Modify: `README.md`

- [ ] **Step 1: The guard's rules fail first.** These two checks fail on the current README:
  - `wc -l README.md` is 240;
  - `rg -c '^## Choose your setup' README.md` finds no match.
- [ ] **Step 2: Write the README in the order of the Global Constraints.**
  - **Above the first heading:**
    - the logo;
    - one badge row: Go Reference, CI, codecov, license, govulncheck;
    - a one-line pitch for both readers;
    - the links: goifc.org, Documentation, Discord, API reference.
  - **Choose your setup:** a table with two rows.
    - Go library: `go get github.com/blox-eng/goifc`.
    - Browser: the release files in a Web Worker, linking `docs/guides/wasm.md`. Leave a placeholder link to the npm issue; Task 4 fills it in.
  - **Why goifc:** five edges, one line each, each with a link:
    - one static binary;
    - the whole job is fastest;
    - every quantity is labelled with where it came from;
    - work budgets on untrusted files;
    - builders with no IFC.

    Then three rows from the benchmark table (whole job, peak memory, install), with a link to the full benchmarks.
  - **What you get:** one bullet per feature, each linking to its docs page. Keep the units as one line. Facades link to `Scene.Facings`.
  - **Used by:** Blox, linked to https://bloxng.com. One sentence: it runs its IFC import on goifc.
  - **Stability:** pre-1.0, pin a version, and a link to the compatibility policy.
  - **Community and contributing:** the issues, `CONTRIBUTING.md`, `AGENTS.md` and Discord.
  - **Security:** a link to `SECURITY.md` and its "What is bounded".
  - **License.**
- [ ] **Step 3: Quickstart.**
  - The Go block is `ExampleAssemble`'s body as a `main`. Note that the package is named `ifc`.
  - The JS block is the wasm guide's "Read an IFC file" block, with one line on where to serve the files.
- [ ] **Step 4: Run the checks.**
  - Copy the Go block into a scratch module that requires the local repo, and run `go build`. Expected: it exits 0.
  - `wc -l README.md`. Expected: under 200.
  - `.github/scripts/check-links.sh` and `make docs`. Expected: both pass.
  - The owner's private-name check on the diff. Expected: no match.
- [ ] **Step 5: Commit:** `docs: rewrite the README for Go and browser developers`

### Task 3: AGENTS.md, CLAUDE.md and the README guard

**Files:**
- Create: `AGENTS.md`, `CLAUDE.md` (one line: `@AGENTS.md`), `.github/scripts/readme-guard.sh`
- Modify: `Makefile` (target `readme-check`), `.github/workflows/ci.yml` (a step in the job that runs the changelog guard, so the guard runs on every PR), `CONTRIBUTING.md` (one line pointing at `AGENTS.md`)

- [ ] **Step 1: Write the guard.** `readme-guard.sh [path]` takes the path as an argument, `README.md` by default, and exits 1 when:
  - the file has 200 lines or more. Message: `README.md: N lines; the limit is 199. Move reference to docs/ (AGENTS.md, "The README").`
  - a required heading is missing, or the required headings are out of order. Message: `README.md: "## X" missing or out of order; the order is fixed (AGENTS.md, "The README").`

  Other level-2 headings are allowed between the required ones.
- [ ] **Step 2: See it fail on the old README.**
  - `git show origin/main:README.md > $TMP/old.md && .github/scripts/readme-guard.sh $TMP/old.md`. Expected: exit 1 with the line-count message.
  - Swap two required headings in a copy of the new README. Expected: exit 1 with the order message, naming the heading.
- [ ] **Step 3: Write `AGENTS.md`.** Use the spec's rules as headings:
  - **"The README":** the order, one bullet per feature, measured numbers, runnable code, under 200 lines, enforced by `make readme-check`.
  - **"Working in this repo":**
    - run `make ci` before a push;
    - the commit types;
    - add an `## Unreleased` entry;
    - synthetic fixtures only;
    - edit the source of an included docs page.
- [ ] **Step 4: Run the checks.**
  - `make readme-check`. Expected: it exits 0 on the new README.
  - `actionlint .github/workflows/ci.yml`, if it is installed. Otherwise, a YAML parse.
- [ ] **Step 5: Commit, in two commits:**
  - `docs: add AGENTS.md with the rules for the README`
  - `ci: check the README's length and section order`

### Task 4: Follow-up issues and review

- [ ] **Step 1: Draft the two issue bodies in the scratchpad:**
  - npm publishing of the browser build;
  - a live demo on goifc.org.

  Create them only after the owner says yes. Then put their numbers in the README's browser row and in the spec, and amend.
- [ ] **Step 2: Review the branch.** Use `builder:review` on `origin/main..HEAD`, with the spec and `make ci && make docs && make readme-check`.

## Spec coverage

| Spec line | Task |
|---|---|
| One screen: what, fit, how to start | Task 2 |
| Edges with measured numbers | Task 2 |
| Blox credit with link | Task 2 |
| README stays short; rules | Task 3 |
| "Loose walls" moves to docs | Task 1 |
| `Scene.Facings` name | Task 2 (after #142) |
| `AGENTS.md` + `CLAUDE.md` | Task 3 |
| `make readme-check` in CI | Task 3 |
| Private rules stay on the machine | Done, outside the repo |
| npm and demo issues | Task 4 |
