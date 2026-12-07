---
name: roux-specify
description: Write or revise a Roux spec (specs/*.md) that roux check accepts. Use when the user wants a spec, design spec, feature spec or requirements for something they plan to build, or wants an existing spec tightened, split or traced to tests.
license: Apache-2.0
---

# Write a Roux spec

A Roux spec is small enough to review in one sitting and precise enough to implement and test
from. The format is defined in `specs/roux-formats.md` of the firstroux repository; `roux check`
enforces it. Never hand-wave the format: run the check.

## Before writing

1. Read the project's `AGENTS.md`, any existing `specs/` and `decisions/`, so IDs and areas don't
   collide and the spec builds on what is already decided.
2. Ask the user only what you can't find: who it's for, what "done" looks like, and what is
   deliberately out of scope. One round of questions, then write.
3. If the spec rests on a choice not yet made (a library, a datastore, a hosting model), say so and
   offer to run the `roux-decide` skill first. A spec must not quietly make stack decisions.

## The shape

```markdown
---
id: SPEC-short-kebab-name
title: One line saying what this delivers
status: draft
owner: <the user's handle>
date: YYYY-MM-DD
decisions: [D-0001]        # decisions this spec rests on; [] if none
---

# Title

## Intent
Two to five sentences: the problem, who has it, and what changes for them.

## Not in scope
- Things a reader might expect but won't get. Be generous here; it prevents scope creep.

## Requirements
- **REQ-AREA-001**: The <system> shall <observable behaviour>.
- **REQ-AREA-002**: When <trigger>, the <system> shall <response>.

## Scenarios
### SCN-001: Short title
Covers: REQ-AREA-001, REQ-AREA-002

Given <state>
When <action>
Then <observable outcome>
```

## Rules that keep specs good

- **EARS openings only:** The, When, While, If (… then), Where. One "shall" per requirement, one
  behaviour per requirement. If you need "and" between two behaviours, write two requirements.
- **Observable, not internal.** "shall return an error naming the missing field", not "shall
  validate input". A test must be able to fail it.
- **IDs are forever.** Never renumber. Retire a requirement by deleting it and leaving its number
  unused. IDs are unique across the whole project, not only the file.
- **Size limit (provisional; the approach may change):** by default the Requirements section holds at most 540 words, about an hour of
  careful review. The project's `roux.yaml` may set other `limits` (`review_words`,
  `requirements`; 0 turns one off), and a spec's header may override them. Past the limit, split
  the spec into thin end-to-end slices: by workflow path, interface, data, or rule, and pull open
  questions out into a decision or a spike. Raising a limit is a deliberate act the user should
  agree to.
- **Every requirement is covered by at least one scenario**, and every scenario's Then is
  something a test can check.
- **Tasks, when one agent run is too little.** If the spec is more than one run's work, end it
  with a `## Tasks` section after the scenarios: one line per thin end-to-end slice, in build
  order, each naming the requirements it delivers, every requirement in exactly one task:
  `- [ ] **TASK-1**: Parse the file and report bad lines. Covers: REQ-AREA-001, REQ-AREA-002`.
  Requirements of a task not yet done (`[ ]`) don't need tests yet, so a spec with tasks can land
  before its code. `roux tasks SPEC` prints the list as JSON for a dispatcher such as Gumbo.
- Status stays `draft` until the user rules it. Don't set `ruled` yourself.

## Finish

1. Run `roux check`. Fix every problem it reports; it reports all of them at once. (With the Roux
   plugin's hook and a `roux.yaml` in the project, it also runs after every edit you make to
   `specs/` or `decisions/`, and its problems come back to you with the edit's result.)
2. If tests exist, run `roux check --trace <test dir>` and report which requirements no test names
   yet. Tests name the IDs they cover in a comment, for example `// covers REQ-AREA-001`.
3. Show the user the requirement list and the out-of-scope list, and ask them to rule it.
4. When it's time to build, `roux packet SPEC-id -o packet.md` bundles the spec with its decisions
   for whoever implements it.
