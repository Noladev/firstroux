---
id: SPEC-roux-formats
title: What a Roux spec and decision record are, and what roux check enforces
status: draft
owner: Noladev
date: 2026-12-05
decisions: []
---

# What a Roux spec and decision record are

## Intent

Give specs and decision records one small, checkable shape, so an agent can implement from a spec
and a script can tell when a spec or a decision has gone wrong: missing pieces, dangling
references, untested requirements, or scores bent to fit a favourite. The format stays plain
Markdown with a short YAML header, readable without any tool.

## Not in scope

- Convention files (the approved stack and its lint rules). They get their own spec.
- Change records that merge into living specs (the OpenSpec-style deltas). Later.
- Rendering specs as HTML.
- Anything that calls a model. `roux check` is deterministic and costs no quota.

## Requirements

### Spec files

- **REQ-FMT-001**: The spec file shall start with a YAML header holding `id`, `title`, `status`, `owner` and `date`, and may hold `decisions` and `max_requirements`.
- **REQ-FMT-002**: The spec `id` shall be `SPEC-` followed by lowercase words joined by hyphens, and shall be unique across the project.
- **REQ-FMT-003**: The spec `status` shall be one of `draft`, `ruled`, `building`, `done` or `retired`.
- **REQ-FMT-004**: The spec body shall contain the sections `Intent`, `Not in scope`, `Requirements` and `Scenarios`, in that order.
- **REQ-FMT-005**: The requirement shall be a list item that starts with a bold ID of the form `REQ-<AREA>-<NNN>` followed by one sentence that contains "shall".
- **REQ-FMT-006**: The requirement sentence shall start with one of the EARS openings: `The`, `When`, `While`, `If`, or `Where`.
- **REQ-FMT-007**: The scenario shall be a level-3 heading `SCN-<NNN>: <title>` followed by a `Covers:` line listing requirement IDs and by `Given`, `When` and `Then` lines.
- **REQ-FMT-008**: The spec shall hold at most `max_requirements` requirements, 25 by default.
- **REQ-FMT-009**: The requirement IDs shall be unique across the project, not only within one spec.

### Decision records

- **REQ-DEC-001**: The decision file shall start with a YAML header holding `id`, `title`, `status`, `date`, `criteria_locked`, `gates` and `criteria`.
- **REQ-DEC-002**: The decision `id` shall be `D-` followed by four digits, and shall be unique across the project.
- **REQ-DEC-003**: The decision `status` shall be one of `scoring`, `proposed`, `ruled`, `superseded` or `rejected`.
- **REQ-DEC-004**: The criteria weights shall be positive integers that sum to 100.
- **REQ-DEC-005**: Where a decision lists options, each option shall mark every gate `pass` or `fail` and score every criterion from 0 to 5.
- **REQ-DEC-006**: When a decision has options, roux check shall compute each option's total as the weighted score out of 100, and shall exclude any option that fails a gate.
- **REQ-DEC-007**: If a decision's status is `proposed` or `ruled`, then the decision shall name a `verdict` that is one of its options and passes every gate.
- **REQ-DEC-008**: If a decision's status is `ruled`, then the decision shall name `ruled_by`, a `ruled` date not earlier than `criteria_locked`, and at least one `enforced_by` entry.

### roux check

- **REQ-CHK-001**: When run in a project, roux check shall validate every spec under `specs/` and every decision under `decisions/` and report every problem it finds, not only the first.
- **REQ-CHK-002**: If a spec references a decision ID that doesn't exist, then roux check shall report it.
- **REQ-CHK-003**: If a scenario covers a requirement ID that doesn't exist in its spec, then roux check shall report it.
- **REQ-CHK-004**: If a requirement is covered by no scenario, then roux check shall report it.
- **REQ-CHK-005**: When roux check finds any problem, it shall exit with a non-zero status.

### Tracing and packets

- **REQ-TRC-001**: When run with `--trace <dir>`, roux check shall report every requirement with no test in that directory that names its ID, and every test that names an ID no spec defines.
- **REQ-PKT-001**: When asked for a packet, roux shall write one Markdown file holding the spec, every decision it references, and the commands that check it.

## Scenarios

### SCN-001: A well-formed spec passes

Covers: REQ-FMT-001, REQ-FMT-002, REQ-FMT-003, REQ-FMT-004, REQ-FMT-005, REQ-FMT-006, REQ-FMT-007, REQ-CHK-001

Given a project whose `specs/` holds one spec with a valid header, the four sections in order, requirements in EARS form and scenarios that cover every requirement
When roux check runs
Then it reports no problems and exits 0

### SCN-002: Every problem is reported at once

Covers: REQ-CHK-001, REQ-CHK-005, REQ-FMT-003, REQ-FMT-005

Given a spec with an unknown status and a requirement without "shall"
When roux check runs
Then it reports both problems in one run and exits non-zero

### SCN-003: Oversized specs are refused

Covers: REQ-FMT-008

Given a spec with 26 requirements and no `max_requirements` in its header
When roux check runs
Then it reports that the spec exceeds 25 requirements

### SCN-004: Requirements must be covered and references must resolve

Covers: REQ-CHK-002, REQ-CHK-003, REQ-CHK-004, REQ-FMT-009

Given a spec that references `D-0099`, which doesn't exist, has a scenario covering `REQ-X-999`, which it doesn't define, has a requirement no scenario covers, and reuses a requirement ID another spec defines
When roux check runs
Then it reports all four problems

### SCN-005: Scores are recomputed, and gates win

Covers: REQ-DEC-004, REQ-DEC-005, REQ-DEC-006

Given a decision whose weights sum to 100 and two options, the higher-scoring of which fails a gate
When roux check runs
Then it prints each option's weighted total out of 100 and marks the gate-failing option excluded

### SCN-006: A verdict must be eligible

Covers: REQ-DEC-001, REQ-DEC-002, REQ-DEC-003, REQ-DEC-007

Given a decision with status `proposed` whose verdict is an option that fails a gate
When roux check runs
Then it reports that the verdict is not eligible

### SCN-007: A ruled decision needs an owner and enforcement

Covers: REQ-DEC-008

Given a decision with status `ruled`, no `ruled_by`, and a `ruled` date earlier than `criteria_locked`
When roux check runs
Then it reports both problems and that `enforced_by` is empty

### SCN-008: Tests trace to requirements

Covers: REQ-TRC-001

Given a tests directory where one test names `REQ-FMT-001` and another names `REQ-NOPE-001`
When roux check runs with `--trace` on that directory
Then it lists every other requirement as untested and reports `REQ-NOPE-001` as unknown

### SCN-009: A packet is self-contained

Covers: REQ-PKT-001

Given a spec that references one decision
When roux packet runs on that spec
Then the output file contains the spec, that decision and the roux check command
