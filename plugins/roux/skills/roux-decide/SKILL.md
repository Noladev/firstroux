---
name: roux-decide
description: Make a stack or design decision as a Roux decision record (decisions/NNNN-*.md) with gates, weighted criteria locked before scoring, researched options and a verdict roux check recomputes. Use when the user is choosing a library, framework, database, host, vendor or architecture, or asks "which should we use".
license: Apache-2.0
---

# Make a Roux decision

A decision record makes a choice reviewable: what had to be true, what mattered and how much, what
was considered, and why the winner won. `roux check` recomputes every total from the header, so
scores can't be bent after the fact. The format is defined in `specs/roux-formats.md` of the
firstroux repository.

## The order matters

1. **Frame it.** One sentence for the question, a short Context section on why it matters now and
   what it constrains.
2. **Gates first.** Must-haves, pass or fail. An option failing any gate is out whatever it scores.
   Keep them few (one to three) and truly non-negotiable.
3. **Criteria and weights, agreed with the user, before looking at options.** Positive integer
   weights summing to 100. Propose them, let the user adjust, then set `criteria_locked` to today
   and set `status: scoring`. Don't change them after scoring starts; if they must change, say so
   openly and re-lock with a new date.
4. **Research the options live.** Check official docs, pricing pages and repositories for each
   one, today. Free tiers, licences and companies change often. Record what you couldn't verify as
   unverified.
   - **Settle every gate with evidence.** Check it the cheapest reliable way: the option's docs or
     repository, its dependency list, or a quick local build or test. Mark `fail` only when the
     evidence says it fails.
   - If you truly can't check a gate, mark it `fail`, say so in the body, and **don't let the
     verdict rest on it**: if the winner only wins because rivals failed unverified gates, the
     decision isn't ready. Tell the user what needs checking instead of proposing.
5. **Score 0–5 per criterion** with a one-line reason each in the body. Put the scores in the
   header so `roux check` computes the totals; copy its totals into the body table, never your own
   arithmetic.
6. **Propose, don't rule.** Set `status: proposed` and `verdict: <option id>`. Name the runner-up,
   what would flip the result, and anything unverified. Only the user rules: they set
   `status: ruled`, `ruled_by`, `ruled` (not earlier than `criteria_locked`) and `enforced_by`.
   - Recommending something other than the top-ranked option is allowed, but only out loud: set
     `verdict_reason` in the header, and `roux check` will demand it if you don't.
   - When a later decision replaces this one, set `status: superseded` and `superseded_by: D-NNNN`.

## Header

```yaml
---
id: D-0001
title: Where the data lives
status: scoring            # scoring | proposed | ruled | superseded | rejected
date: YYYY-MM-DD
criteria_locked: YYYY-MM-DD
gates:
  - { id: G1, text: Works offline }
criteria:
  - { id: C1, text: "Costs $0, durably", weight: 60 }   # quote text containing commas
  - { id: C2, text: Simple to test, weight: 40 }
options:
  - { id: A, name: Option A, gates: { G1: pass }, scores: { C1: 4, C2: 3 } }
verdict: A
---
```

Body sections: Context, Criteria (locked before scoring), Options considered, Scores, Decision,
Consequences, Enforced by.

## Enforced by

A decision nobody enforces decays. Propose at least one concrete check that keeps it true in the
code: a lint rule, a dependency allowlist, a test, a CI step. The user confirms it when ruling.

## Finish

Run `roux check`. It prints each option's total, marks excluded options, and reports every
problem at once. Fix them, then show the user the ranking and ask them to rule.
