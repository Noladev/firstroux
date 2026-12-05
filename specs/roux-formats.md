---
id: SPEC-roux-formats
title: What a Roux spec and a Roux decision record are
status: draft
owner: Noladev
date: 2026-12-05
decisions: []
---

# What a Roux spec and a Roux decision record are

## Intent

Give specs and decision records one small, checkable shape, so an agent can implement from a spec
and a script can tell when a spec or a decision has gone wrong. The format stays plain Markdown
with a short YAML header, readable without any tool. Where the files live, how references between
them resolve, and what `roux check` prints are in `SPEC-roux-check`.

## Not in scope

- Convention files (the approved stack and its lint rules). They get their own spec.
- Change records that merge into living specs (the OpenSpec-style deltas). Later.
- Contracts (OpenAPI, JSON Schema) attached to specs. Later.
- Rendering specs or decisions as HTML.
- Required sections in a decision's body. The body is free-form Markdown; the `roux-decide` skill
  suggests sections, and the header carries everything a script checks.
- Storing option totals in the file. They are always computed, never written, so they can't drift.
- Extra header fields for `rejected` decisions; the body says why.

## Requirements

### Spec files

- **REQ-FMT-001**: The spec file shall start with a YAML header holding `id`, `title`, `status`, `owner` and `date`, and may hold `decisions` (a list of decision IDs) and `max_requirements` (a positive integer).
- **REQ-FMT-002**: The spec `id` shall be `SPEC-` followed by lowercase words joined by hyphens.
- **REQ-FMT-010**: The spec `id` shall be unique across the project.
- **REQ-FMT-003**: The spec `status` shall be one of `draft`, `ruled`, `building`, `done` or `retired`.
- **REQ-FMT-004**: The spec body shall contain the level-2 sections `Intent`, `Not in scope`, `Requirements` and `Scenarios`, in that order.
- **REQ-FMT-005**: The requirement shall be a list item in the Requirements section that starts with a bold ID of the form `REQ-<AREA>-<NNN>` followed by one sentence that contains "shall".
- **REQ-FMT-006**: The requirement sentence shall start with one of the EARS openings: `The`, `When`, `While`, `If`, or `Where`.
- **REQ-FMT-007**: The scenario shall be a level-3 heading `SCN-<NNN>: <title>` in the Scenarios section, followed by a `Covers:` line listing requirement IDs and by lines starting `Given`, `When` and `Then`.
- **REQ-FMT-008**: The spec shall hold at most `max_requirements` requirements, 25 when the header doesn't set it.
- **REQ-FMT-009**: The requirement IDs shall be unique across the project, not only within one spec.
- **REQ-FMT-011**: The scenario IDs shall be unique within their spec.

### Decision records

- **REQ-DEC-001**: The decision file shall start with a YAML header holding `id`, `title`, `status`, `date`, `criteria_locked`, `gates` (a list of `id` and `text`) and `criteria` (a list of `id`, `text` and `weight`).
- **REQ-DEC-002**: The decision `id` shall be `D-` followed by four digits.
- **REQ-DEC-009**: The decision `id` shall be unique across the project.
- **REQ-DEC-003**: The decision `status` shall be one of `scoring`, `proposed`, `ruled`, `superseded` or `rejected`.
- **REQ-DEC-004**: The criteria weights shall be positive integers that sum to 100.
- **REQ-DEC-005**: Where a decision has options, each option shall be an entry in the header's `options` list holding `id`, `name`, a `gates` map marking every gate `pass` or `fail`, and a `scores` map scoring every criterion from 0 to 5.
- **REQ-DEC-006**: The option's total shall be computed, not stored, as the sum over criteria of weight times score divided by 5, a number from 0 to 100.
- **REQ-DEC-010**: The option that fails any gate shall be excluded from the ranking, whatever its total.
- **REQ-DEC-007**: If a decision's status is `proposed` or `ruled`, then its header shall name a `verdict` that is the `id` of an option that is not excluded.
- **REQ-DEC-008**: If a decision's status is `ruled`, then its header shall hold `ruled_by`, a `ruled` date not earlier than `criteria_locked`, and an `enforced_by` list with at least one entry.
- **REQ-DEC-011**: If the verdict's total is lower than the top-ranked option's, then the header shall hold a non-empty `verdict_reason`.
- **REQ-DEC-012**: If a decision's status is `superseded`, then its header shall name `superseded_by`, a decision ID.

## Scenarios

### SCN-001: A well-formed spec passes

Covers: REQ-FMT-001, REQ-FMT-002, REQ-FMT-003, REQ-FMT-004, REQ-FMT-005, REQ-FMT-006, REQ-FMT-007

Given a spec with a valid header, the four sections in order, requirements in EARS form and scenarios that cover every requirement
When roux check runs
Then it reports no problems

### SCN-002: Shape problems are named

Covers: REQ-FMT-002, REQ-FMT-003, REQ-FMT-004, REQ-FMT-005, REQ-FMT-006, REQ-FMT-007

Given a spec with the id `widget`, an unknown status, no Not in scope section, a requirement without "shall", one starting "Pushed," and a scenario without a When line
When roux check runs
Then it reports each of those problems

### SCN-003: Oversized specs are refused

Covers: REQ-FMT-008

Given a spec with 26 requirements and no `max_requirements` in its header
When roux check runs
Then it reports that the spec has 26 requirements and the cap is 25
And with `max_requirements: 30` in the header it reports no problem

### SCN-004: IDs are unique

Covers: REQ-FMT-009, REQ-FMT-010, REQ-FMT-011, REQ-DEC-009

Given two specs with the same id that define the same requirement ID, a spec with two scenarios numbered `SCN-001`, and two decisions with the same id
When roux check runs
Then it reports the duplicate spec id, requirement ID, scenario ID and decision id

### SCN-005: Scores are recomputed, and gates win

Covers: REQ-DEC-004, REQ-DEC-005, REQ-DEC-006, REQ-DEC-010

Given a decision with weights 60 and 40, option A scoring 3 and 4, and option B scoring 5 and 5 but failing a gate
When roux check runs
Then option A's total is 68 and option B is excluded

### SCN-006: Bad decision headers are named

Covers: REQ-DEC-001, REQ-DEC-002, REQ-DEC-003, REQ-DEC-004, REQ-DEC-005

Given decisions with the id `D-1`, the status `done`, no `criteria_locked`, weights summing to 90, a score of 7 and an option that doesn't mark a gate
When roux check runs
Then it reports each of those problems

### SCN-007: A verdict must be eligible

Covers: REQ-DEC-007

Given a decision with status `proposed` whose verdict is an option that fails a gate
When roux check runs
Then it reports that the verdict is not eligible

### SCN-008: A ruled decision needs an owner, a date and enforcement

Covers: REQ-DEC-008

Given a decision with status `ruled`, no `ruled_by`, a `ruled` date earlier than `criteria_locked` and no `enforced_by`
When roux check runs
Then it reports all three problems
And a ruled decision with all three set correctly passes

### SCN-009: Overriding the ranking takes a reason

Covers: REQ-DEC-011

Given a proposed decision whose verdict scores 60 while another eligible option scores 68
When roux check runs
Then it reports that a `verdict_reason` is needed
And with a `verdict_reason` it passes

### SCN-010: Superseded decisions point forward

Covers: REQ-DEC-012

Given a decision with status `superseded` and no `superseded_by`
When roux check runs
Then it reports that `superseded_by` is needed
