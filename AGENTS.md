# AGENTS.md — Beamfall Plugin SDK

The Go contract that teaches [Beamfall Core](https://github.com/beamfall/core) a new kind of
library. Exported API changes affect consumers of `github.com/beamfall/plugin-sdk`.
The standalone enrichment module uses only the standard library.

> **This file is canonical.** `CLAUDE.md` is a symlink to it — edit `AGENTS.md`, never maintain a
> second copy.

> **Documentation:** keep public docs in `README.md`, `COMPATIBILITY.md`, `CONTRIBUTING.md`,
> `SECURITY.md`, `docs/` and this file. When this repo is checked out inside the Beamfall multi-repo
> workspace, also follow that workspace's `DOCUMENTATION-GOVERNANCE.md` before adding, moving, or
> archiving any doc.

Use normal repo-local CLI and shell tools.

## Layout

- Module root — the `Bundle` manifest and its fail-closed validation, fixed vocabularies, entity,
  field, layout, scraper and importer specs, the `FilenameParser`/`MatchScorer` seams and locale
  strings.
- `sdktest/` — conformance harness plugins run from their own tests; `scrobble/`, `catalogindex/`,
  `compatibility/` — supporting packages (`compatibility/matrix.json` is the recorded matrix).
- `contracts/` — downstream conformance receipt schema and validator.
- `docs/` — hand-written guides plus generated `docs/reference/`; `llms.txt`, `llms-full.txt`.
- `script/` — gate, docs generator (`gen-docs.sh`, `godoc2md/`) and contract tests; `tools/` —
  pinned tool module; `testing/coverage-floor.json` — per-package coverage floors.

## Build and test

- `go test ./...` — unit tests, including the `sdktest` harness's own tests.
- `script/gate.sh` — full local gate: gate concurrency and SDK consumer fan-out contracts, release
  identity, gofmt, vet, test, per-package coverage, golangci-lint. Requires `golangci-lint` on
  `PATH`.
- `make gate-affected BASE=<sha>` — narrowed tier (CORE-4887): `corvint test --base` on the packages the change reaches, plus the
  static checks (`make gate-affected-static`: everything but the full test run and coverage floors).
  A FULL, incomplete or unreadable Corvint plan runs the full gate instead. Not a merge gate.
- `.github/workflows/` — `conformance.yml` (lint plus downstream plugin conformance) and
  `test-depth.yml` (required parser fuzz targets). Keep the local gate and the workflows in step.

## Conventions

- `.golangci.yml` is the canonical lint rule set for Beamfall plugins; plugin repos copy it verbatim
  and pin the same `golangci-lint` version as `conformance.yml`. Change it here first.
- Docs: run `script/gen-docs.sh` after any exported-API or doc-comment change and commit the
  outputs. Hand-authored prose lives only in `README.md`, `COMPATIBILITY.md`,
  `docs/plugin-authoring.md` and `docs/registry-admission-runbook.md`; never hand-edit
  `docs/reference/*.md`, `llms.txt` or `llms-full.txt`.
- Exported API follows the versioning policy in `COMPATIBILITY.md`: patch releases stay
  source-compatible; a pre-1.0 breaking change ships in a minor release together with coordinated
  first-party plugin updates.

## Preview first

For routine edits, implement the request, run the smallest useful check and put the result
on an isolated preview or test device. Give the owner the link or build and a short test
step immediately. Iterate there. Fix small in-scope bugs directly without a separate ticket,
review, PR, preflight or full gate per edit. Track unresolved work in the existing queue.
Use fresh or isolated data and read-only source media. Check security, authentication,
destructive operations, migrations and contracts before exercising them.
Batch accepted changes for integration. Use scoped checks where permitted and reserve
required full gates for the combined head, high-risk changes and releases. A preview
never supplies a merge receipt. Existing spec, signing and release rules still apply.

## Corvint context

Before editing, read `corvint context --path <path>` or `corvint impact <path>...`; before choosing tests,
run `corvint affected --base <origin/main sha>`. **Integration verification:** `script/gate.sh`.

## Contributing and license

- Licensed under the GNU AGPL v3 (`LICENSE`). Preserve license headers and third-party notices.
- External contributions need an accepted Beamfall Contributor License Agreement first: see
  `CONTRIBUTING.md` and `CLA.md`. Report vulnerabilities as described in `SECURITY.md`, not in
  public issues.

## Spec-driven changes (OpenSpec)

New or changed behaviour needs an OpenSpec change in `openspec/changes/<id>/` committed before the
code: `proposal.md` (naming its `CORE` ticket), the spec delta and `tasks.md`. A fix that restores an
existing requirement or ADR cites it instead. Tickets stay the work queue; `tasks.md` is a
checklist. Existing ADRs and `docs/` stay canonical; do not backfill specs. Run
`openspec validate --all --strict` before review and `openspec archive <id>` after landing, before
completing the ticket. Agent commands are generated per checkout with `openspec update`. The
workflow is specified in beamfall/core, `openspec/changes/adopt-openspec/`.

**`script/gate.sh` takes the machine gate slot** (CORE-1470): a full gate runs its slot contract test
(`script/gate_slot_test.sh`) and gofmt first, then queues for core's machine-wide gate slot
(`../beamfall/script/gate-slot.py`, or `$CORE_REPO`), so one full gate runs on the machine at a time
across repositories. A waiting gate prints the holder and its queue position;
`BEAMFALL_GATE_SLOT_NOWAIT=1` exits 69 with `GATE_SLOT_BUSY` instead, and
`python3 ../beamfall/script/gate-slot.py --status` shows the queue. Named steps and self-test runs do
not queue. Without a core checkout the gate says so and runs without the slot.
