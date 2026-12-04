# README for open-source traction — design

Status: approved by the owner, 2026-12-04.

## Intent

More developers should find goifc, try it and adopt it. The README is the
front door. It speaks to two readers equally: a Go developer who processes
IFC on a server, and a browser developer who reads or builds IFC in a page.
It leads with what only goifc has, not with a copy of other IFC libraries.

## Goals

- A visitor knows in one screen what goifc is, whether it fits them, and
  how to start, in Go or in the browser.
- The README states goifc's edges with measured numbers and links to the
  method:
  - one static binary;
  - the whole job (parse, walk, tessellate) is the fastest of the libraries measured;
  - every quantity is labelled with where it came from;
  - work budgets on untrusted files;
  - builders that need no IFC file.
- The README credits its production user: Blox, linked to https://bloxng.com.
- The README stays short as goifc grows. Written rules say what goes in it
  and what goes in `docs/`.

## Non-goals

- Publishing the browser build on npm. This gets its own issue.
- A live demo on goifc.org. This gets its own issue.
- Changes to `www/`, the docs theme or the API.

## Anti-goals

- A claim with no measurement behind it, such as "fastest" with no link.
- A README that grows by one section per feature.
- A JS quickstart that does not run as written.

## Approaches

1. **A README rewrite, plus separate issues for npm and the demo.** Chosen
   by the owner. It fixes the front page now. The two gaps become tracked
   issues, not silent ones.
2. Ship npm and a live demo first, then rewrite. Rejected: it blocks the
   rewrite on two projects that each need their own design.
3. One README per audience: a short root page plus `wasm/README.md`.
   Rejected: the front page, the only one most visitors read, would stop
   making the case for browser developers.

## The README, in order

1. The logo, the title and one row of badges.
   The badges are Go Reference, CI, coverage, license and govulncheck.
2. A one-line pitch for both readers. Then the links: goifc.org,
   Documentation, Discord, API reference.
3. **Choose your setup**: a table with one row per setup. The rows are the
   Go library (`go get`) and the browser, a Web Worker that the release
   files serve. The browser row links the npm issue until it lands.
4. **Quickstart**: a short Go example (read a file, print the volumes) and
   a short JS example (start the worker, read a file). Both are taken from
   tested code: `example_test.go` and the wasm guide.
5. **Why goifc**: the five edges, one line each, each with a link. Then a
   three-row cut of the benchmark table (whole job, peak memory, install
   size), with a link to the full benchmarks.
6. **What you get**: the feature list, one bullet each, with a link to its
   page in the docs.
7. **Used by**: Blox (https://bloxng.com), which runs its IFC import on goifc.
8. **Stability**: pre-1.0, pin a version. Link to the compatibility policy.
9. **Community and contributing**, **Security**, **License**.

The "Loose walls" section and its checks table move to a new section of
`docs/guides/builders.md`. The docs site does not document `FindJoins`
today, so the move also closes that gap. The "Units" paragraph becomes one
line under What you get.

The README uses the name `Scene.Facings`, from #142, which merges first.

## Rules for working on the README

`AGENTS.md` at the repo root holds them. It is public, and it is for any
contributor and any coding agent. `CLAUDE.md` holds one line, `@AGENTS.md`,
so that Claude Code reads the same file. The rules:

- The section order above is fixed. A new section needs a reason in the PR.
- A feature adds at most one bullet with a link to `docs/`. Its reference,
  tables and examples go in `docs/`.
- Every number has a measurement and a link to its method.
- Every code block runs as written, and it comes from tested code.
- The README stays under 200 lines.
- `AGENTS.md` also says how to work in the repo: `make ci` before a push,
  the Conventional Commit types, an `## Unreleased` changelog entry,
  synthetic test fixtures only, and edit the source of an included docs page.

A guard backs the rules: `make readme-check`, run in CI. It fails when the
README is over 200 lines, or when a required heading is missing or out of
order. Its error names the rule in `AGENTS.md`.

Rules that are private to the owner stay on the owner's machine, never in
the repo.

## Follow-up issues

- Publish the browser build on npm, so `npm install` works.
- A live demo on goifc.org: drop an IFC file and see its quantities and
  model.

## Left to the builder

- The exact pitch line and the wording of each edge.
- The format of the badge row.
- How `make readme-check` parses the headings.
