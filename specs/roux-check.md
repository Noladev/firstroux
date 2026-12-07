---
id: SPEC-roux-check
title: What roux check, roux check --trace and roux packet do
status: draft
owner: Noladev
date: 2026-12-05
decisions: []
---

# What roux check, roux check --trace and roux packet do

## Intent

`roux check` tells a person or an agent, in one run and without calling any model, everything
wrong with a project's specs and decisions (the formats are in `SPEC-roux-formats`), and shows how
each decision's options rank, since a ranking is what a reviewer checks first. A project's own
`roux.yaml` sets the size limits its specs are checked against (the limits themselves are
defined in `SPEC-roux-formats`). `--trace` finds the
gaps between specs and tests: requirements no test names yet, and tests naming requirements that
don't exist (usually a typo or a deleted requirement). `roux packet` hands one spec, with everything it rests on, to
whoever builds it, so the builder doesn't have to hunt through the repository.

## Not in scope

- Anything that calls a model. Model-based review is Gumbo's lagniappe check, not Roux.
- Running the tests. `--trace` reads test files for requirement IDs; it doesn't execute them.
- Printing the full requirement-to-test map. `--trace` reports gaps only, for now.
- Configurable test-file patterns or ignore rules. The fixed patterns cover Go, JavaScript,
  TypeScript and Python conventions; others come when a project needs them.
- Checking a single file. `roux check` always checks a whole project, chosen with `--root`.
- Machine-readable (JSON) output. Later, when an agent integration needs it.
- Blocking work on specs whose decisions aren't ruled yet. The packet marks them instead.
- Watching files or running as a server.

## Requirements

### roux check

- **REQ-CHK-009**: The roux check command shall check the project in the directory given with `--root`, or in the current directory when `--root` is not given.
- **REQ-CHK-001**: When run, roux check shall read every `.md` file under `specs/` as a spec and every `.md` file under `decisions/` as a decision, skipping `README.md` and files whose names start with `_`.
- **REQ-CHK-002**: The roux check output shall list every problem it finds, not only the first, each on its own line as `<path>:<line>: <message>` or `<path>: <message>`.
- **REQ-CHK-003**: If a spec's `decisions` list names a decision ID that doesn't exist, then roux check shall report it.
- **REQ-CHK-008**: If a spec's `decisions` list names a decision whose status is `rejected` or `superseded`, then roux check shall report it.
- **REQ-CHK-004**: If a scenario's `Covers:` line names a requirement ID its spec doesn't define, then roux check shall report it.
- **REQ-CHK-005**: If a requirement is named by no scenario's `Covers:` line, then roux check shall report it.
- **REQ-CHK-007**: When a decision has options, roux check shall print each option's total out of 100, highest first, and mark excluded options and the verdict.
- **REQ-CHK-010**: Where the project root holds `roux.yaml`, roux check shall apply its `limits` to every spec, except a limit the spec's own header sets.
- **REQ-CHK-011**: If `roux.yaml` or a spec header sets an unknown limit or a negative one, then roux check shall report it.
- **REQ-CHK-006**: When roux check finds any problem, or any untested requirement when run with `--trace`, it shall exit with status 1, and otherwise with status 0.

### Tracing

- **REQ-TRC-003**: When run with `--trace <dir>`, roux check shall treat as tests the files under that directory whose names contain `_test.`, `.test.` or `.spec.` or start with `test_`, skipping directories whose names start with `.` and `node_modules`, `vendor` and `testdata` directories.
- **REQ-TRC-001**: When run with `--trace <dir>`, roux check shall list as untested every requirement whose ID appears in no test file.
- **REQ-TRC-002**: When run with `--trace <dir>`, roux check shall report every requirement ID that appears in a test file but is defined by no spec.

### Packets

- **REQ-PKT-001**: When `roux packet` is given a spec's id or its path, roux shall build the packet for that spec.
- **REQ-PKT-004**: The packet shall be one Markdown document holding the spec, every decision the spec references, and the commands `roux check` and `roux check --trace .`.
- **REQ-PKT-005**: Where `-o <file>` is given, roux packet shall write the packet to that file, and otherwise to standard output.
- **REQ-PKT-002**: If a decision in a packet is not `ruled`, then the packet shall say so above that decision.
- **REQ-PKT-003**: If the named spec doesn't exist, then roux packet shall exit non-zero without writing a packet.

## Scenarios

### SCN-001: A clean project passes

Covers: REQ-CHK-001, REQ-CHK-006, REQ-CHK-009

Given a project with one valid spec, one valid decision, a `README.md` and a `_template.md` in `specs/`
When roux check runs with `--root` pointing at it, and again from inside it without `--root`
Then both runs check the spec and the decision only, report no problems and exit 0

### SCN-002: Every problem is reported at once

Covers: REQ-CHK-002, REQ-CHK-006

Given a spec with an unknown status and a requirement without "shall"
When roux check runs
Then it reports both problems, each on its own line starting with the spec's path, and exits 1

### SCN-003: References must resolve

Covers: REQ-CHK-003, REQ-CHK-004, REQ-CHK-005

Given a spec that references `D-0099`, which doesn't exist, has a scenario covering `REQ-X-999`, which it doesn't define, and has a requirement no scenario covers
When roux check runs
Then it reports all three problems

### SCN-004: Specs can't rest on rejected decisions

Covers: REQ-CHK-008

Given a spec that references a decision whose status is `rejected`
When roux check runs
Then it reports that the spec rests on a rejected decision

### SCN-005: Decision totals are printed

Covers: REQ-CHK-007

Given a decision whose option A totals 68 and whose option B fails a gate
When roux check runs
Then it prints A with 68.0 / 100 marked as the verdict, and B marked excluded

### SCN-006: Tests trace to requirements

Covers: REQ-TRC-001, REQ-TRC-002, REQ-TRC-003

Given a tests directory where `a_test.go` names one requirement, `b.test.ts` names `REQ-NOPE-001`, and `notes.txt` names another requirement
When roux check runs with `--trace` on that directory
Then it lists the requirement named only in `notes.txt` as untested, reports `REQ-NOPE-001` as unknown, and exits 1

### SCN-007: A packet is self-contained

Covers: REQ-PKT-001, REQ-PKT-002, REQ-PKT-003, REQ-PKT-004, REQ-PKT-005

Given a spec that references one decision with status `proposed`
When roux packet runs on that spec's id with `-o`, and again on its path without `-o`
Then the file and standard output both hold the spec, the decision marked as not ruled, and the roux check commands
And roux packet on a spec that doesn't exist exits non-zero

### SCN-008: Projects set their own limits

Covers: REQ-CHK-010, REQ-CHK-011

Given a project whose `roux.yaml` sets `limits: {review_words: 20}`, a spec whose Requirements section holds 25 words, and a second such spec whose header sets `limits: {review_words: 30}`
When roux check runs
Then it reports the first spec as over its limit of 20, and not the second
And with `limits: {pages: 3}` or `limits: {review_words: -1}` in `roux.yaml` it reports the unknown or negative limit
