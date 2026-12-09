---
id: SPEC-roux-trace-map
title: Print which tests cover each requirement of a spec
status: ruled
owner: Noladev
date: 2026-12-08
decisions: []
---

# Print which tests cover each requirement of a spec

## Intent

`roux check --trace` reports only gaps: requirements no test names, and test IDs no spec
defines. A reviewer of a change, or a dispatcher writing a pull request's evidence, also needs the
other half: for one spec, which test files cover each requirement. `roux trace SPEC` prints that
map, using the same test files `--trace` reads.

## Not in scope

- Running the tests, or saying whether they pass.
- Naming test functions or lines; the map names files.
- A map of every spec at once, and machine-readable (JSON) output.
- Changing what `roux check --trace` reports.
- Failing on gaps: `roux trace` reports, and `roux check --trace` is the gate.

## Requirements

- **REQ-TRM-001**: The `roux trace` command shall take a spec's ID or file path and print a Markdown table with the columns `Requirement` and `Tests` and one row per requirement of that spec, in the spec's order.
- **REQ-TRM-002**: The `roux trace` command shall list in each row's `Tests` cell every test file that names the requirement's ID, matched as `roux check --trace` matches it, as paths relative to the project root with `/` separators, sorted by path and separated by commas.
- **REQ-TRM-003**: The `roux trace` command shall treat as test files the same files `roux check --trace` does, under the directory `--tests` names, the project root by default.
- **REQ-TRM-004**: Where no test file names a requirement, its row shall say `untested`, or `waiting on TASK-N` when the requirement belongs to a task that isn't done.
- **REQ-TRM-005**: If the spec isn't found, then `roux trace` shall say so and exit with status 2.

## Scenarios

### SCN-001: A covered spec

Covers: REQ-TRM-001, REQ-TRM-002, REQ-TRM-003

Given a spec with two requirements, one named in `a_test.go` and `pkg/b_test.go`, the other in `pkg/b_test.go`
When `roux trace` runs on the spec's ID
Then it prints two rows in the spec's order, the first naming `a_test.go` and `pkg/b_test.go`

### SCN-002: Gaps

Covers: REQ-TRM-004

Given a spec with an untested requirement, and another that belongs to an open TASK-2 and no test names
When `roux trace` runs on the spec's file path
Then the first row says `untested` and the second says `waiting on TASK-2`

### SCN-003: No such spec

Covers: REQ-TRM-005

Given a project with no spec `SPEC-missing`
When `roux trace SPEC-missing` runs
Then it says the spec wasn't found and exits 2

## Tasks

- [ ] **TASK-1**: Add `roux trace`, reusing the trace's test-file scan. Covers: REQ-TRM-001, REQ-TRM-002, REQ-TRM-003, REQ-TRM-004, REQ-TRM-005

## Ruling

Ruled 2026-12-08 by delegate, under the owner's standing instruction to rule factory specs that a
cross-family lagniappe review approves. Antigravity approved the draft and the clarified text with
notes only; two of those notes (exact ID matching, gaps not failing) were applied before ruling.
