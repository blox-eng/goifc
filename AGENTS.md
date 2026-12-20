# AGENTS.md

Rules for anyone who changes goifc: people, and the coding agents they work
with. `CONTRIBUTING.md` has the full process. This file has the rules an agent
needs before it edits.

## The README

The README is the front door for two readers: a Go developer who processes
IFC on a server, and a browser developer who reads or builds IFC in a page.
Its job is to show each of them in one screen what goifc is, why it is
different, and how to start. Reference belongs in `docs/`.

- **The order is fixed.** The level-2 headings are, in this order:
  1. `## Choose your setup`
  2. `## Quickstart`
  3. `## Why goifc`
  4. `## What you get`
  5. `## Used by`
  6. `## Stability`
  7. `## Community and contributing`
  8. `## Security`
  9. `## License`

  A new level-2 section needs a reason in the pull request.
- **One bullet per feature.** A new feature adds at most one bullet to
  "What you get", with a link to its page in `docs/`. Its reference, tables
  and examples go in that page. Add the page to `mkdocs.yml` if it is new.
- **Measured numbers only.** Every number has a measurement behind it and a
  link to the method, such as `docs/benchmarks.md`. Do not write "fastest",
  "safest" or "best" without that link.
- **Code that runs.** Every code block runs as written and comes from tested
  code: the Go block compiles against the current API, and the JS block
  matches `docs/guides/wasm.md`, which `wasm/test/goifc.test.mjs` exercises.
  When you rename an API, update the README in the same pull request.
- **Short.** The README stays under 200 lines.
- **Used by** lists users who asked to be listed, one line each, with a link.

`make readme-check` enforces the length and the order. CI runs it on every
pull request. Its error names the rule that failed.

## Working in this repo

- Run `make ci` before you push: lint, tests, govulncheck and the parity
  gates. `make docs` builds the docs site strictly, so a broken link fails.
- Commits are [Conventional Commits](https://www.conventionalcommits.org/).
  The type is one of `feat, fix, cicd, chore, patch, release, test, docs,
  refactor, ci, dev`. CI rejects any other type.
- A change a user can see adds an entry under `## Unreleased` in
  `CHANGELOG.md`. A release publishes that section as its notes.
- Test fixtures are synthetic: an IFC file you wrote for the test, or one from
  a public corpus. Never commit a real project's model.
- `docs/step.md` and `docs/changelog.md` include `step/README.md` and
  `CHANGELOG.md`. Edit the source file, not the page.
- A bug fix or a new behaviour comes with a test. A change to parsing or
  geometry output adds or updates a fixture under `testdata/`.
