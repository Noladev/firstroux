---
id: SPEC-roux-tasks
title: Tasks, splitting a spec into slices an agent can build one at a time
status: ruled
owner: Noladev
date: 2026-12-07
decisions: []
---

# Tasks, splitting a spec into slices an agent can build one at a time

## Intent

A spec too big for one agent run fails more often (METR, in [docs/SIZING.md](../docs/SIZING.md)),
and a ruled spec can't land before its code, because `roux check --trace` wants a test for every
requirement. Tasks fix both. A spec may end with a `Tasks` section: an ordered list of thin
end-to-end slices (SPIDR, also in SIZING), one line each, each naming the requirements it
delivers and marked done with a checkbox. Roux checks the list, wants tests only for requirements
of finished tasks, and prints the list as JSON so a dispatcher can build one task per run without
reading the spec format. One line per task keeps the list shorter than the code, unlike generated
task lists (CONCEPT §3.6).

## Not in scope

- Dependencies between tasks other than their order.
- Estimating a task's size or cost; Gumbo measures runs.
- Writing the tasks. The `roux-specify` skill suggests them; a person or agent writes them.

## Requirements

### Format

- **REQ-TSK-001**: Where a spec has a level-2 `Tasks` section, it shall come after the Scenarios section.
- **REQ-TSK-002**: The task shall be a list item in the Tasks section of the form `[ ] **TASK-<N>**: <text> Covers: <requirement IDs>`, with `[x]` in place of `[ ]` once it is done.
- **REQ-TSK-003**: The task IDs shall be unique within their spec.
- **REQ-TSK-004**: Where a spec has tasks, each of its requirements shall be covered by exactly one task.
- **REQ-TSK-005**: The task shall cover only requirements of its own spec.
- **REQ-TSK-006**: If a spec's status is `done`, then every task in it shall be done.

### Trace

- **REQ-TSK-007**: When tracing, `roux check` shall not report a requirement as untested while the task covering it isn't done.
- **REQ-TSK-008**: When tracing, `roux check` shall print how many requirements wait on tasks not yet done, without failing because of them.

### Output

- **REQ-TSK-009**: The `roux tasks <spec>` command shall print the spec's tasks in order as a JSON list, each with `id`, `done`, `text`, `covers` and `prompt`.
- **REQ-TSK-010**: The task's `prompt` shall tell an agent to build that task alone, give the text of each requirement it covers, and say to mark the task done when its tests pass.
- **REQ-TSK-011**: Where a spec has no Tasks section, `roux tasks` shall print an empty JSON list.

## Scenarios

### SCN-001: A spec split into tasks

Covers: REQ-TSK-001, REQ-TSK-002, REQ-TSK-007, REQ-TSK-008

Given a spec with two requirements, a Tasks section after Scenarios with one done task covering the first and one open task covering the second, and a test naming only the first
When `roux check --trace` runs
Then it reports no problems, nothing untested and one requirement waiting on tasks, and exits 0

### SCN-002: Task list problems are named

Covers: REQ-TSK-001, REQ-TSK-002, REQ-TSK-003, REQ-TSK-004, REQ-TSK-005, REQ-TSK-006

Given specs with a Tasks section before Scenarios, a task without `Covers:`, two tasks numbered `TASK-1`, a requirement in no task, a requirement in two tasks, a task covering another spec's requirement, and a `done` spec with an open task
When `roux check` runs
Then it reports each of those problems

### SCN-003: Tasks as JSON

Covers: REQ-TSK-009, REQ-TSK-010, REQ-TSK-011

Given the spec from SCN-001, and a spec with no Tasks section
When `roux tasks` runs on each
Then the first prints two tasks in order with their done marks, and the open task's prompt names it and quotes its requirement's text; the second prints `[]`

## Ruling

Ruled 2026-12-07 by delegate, under the owner's standing instruction to rule factory specs that a
cross-family lagniappe review approves. Antigravity approved the first draft with notes only.
