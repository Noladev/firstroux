# firstroux: concept draft v0

> *First, you make a roux.* Every Louisiana dish starts with one; every build starts with the spec.
> firstroux is the spec engine. **Gumbo** is the lightweight software factory it feeds.
> Status: concept. Nothing built. This doc is the seed for the real spec, and the first thing the
> engine should eventually be able to produce about itself.

## 1. Why this project

Two goals at once:

1. **Immediate utility.** An agent-driven tool (Claude Code, Antigravity, others later) for making tech-stack decisions against
   explicit criteria and turning designs into *executable* specs: specs whose claims a script can
   check, not prose that drifts. Usable on our own projects from week one.
2. **A small, real project to prove out a right-sized software factory on.** It is new, small,
   owned by us, and low blast radius, so we can run the factory loop on it end to end and measure
   what happens. Later, its output (spec packets) becomes the factory's input.

## 2. The deckless pattern, applied

Deckless works because the human never touches the source: Claude Code does, guided by `skills/`
docs, held in line by non-negotiable conventions (`brand.css` tokens) and deterministic scripts
(`preview`, `i18n:check`, `bundle`). The human iterates in plain language from a `COMMANDS.md`
cheat sheet, and the output is a self-contained bundle in `dist/`.

| Deckless | firstroux |
|---|---|
| Topic (unit of content), made of steps | **Decision** (an ADR) and **Spec** (a design spec), made of numbered clauses |
| `brand.md` / `brand.css`: tokens you must use | **`conventions/`**: the approved stack, patterns and rules ("the radar") you must use or explicitly override |
| `skills/AUTHORING.md`, `STYLE.md`, `BUNDLE.md` | `skills/DECIDE.md`, `SPECIFY.md`, `CHECK.md`, `PACKET.md` |
| "Propose the step sequence first, get an OK, then build" | "Propose the options and criteria first, get an OK, then score"; "outline the clauses first, then write" |
| `npm run preview` (screenshots) | `roux check` (lint, schema, trace coverage, conformance) |
| `i18n:check` (mechanical gate) | `roux check --strict` in a hook and in CI |
| Bundle → one offline `.html` in `dist/` | **Spec packet** → one file an agent or a human implements from (plus rendered HTML for reading) |
| `COMMANDS.md` phrases | Same: "Decide our queue for <project>", "Spec the <feature>", "Check <spec> against <project>" |

## 3. Core objects

### 3.1 Conventions (the approved defaults)
- Per-scope (org-wide → project) YAML + short prose: approved languages, frameworks, data stores,
  hosting, testing tools, patterns, with a status for each: `adopt | trial | hold | retired`.
- Every convention has a **check** where possible (a dependency allowlist, a lint rule, a
  file-layout rule). A convention with no possible check is flagged as "soft".
- Changing a convention requires a Decision. That's the audit trail.

### 3.2 Decisions (stack and design choices)
- An ADR-style document with a machine-readable header: problem, **criteria with weights**,
  options considered, scores with evidence links, verdict, consequences, **enforcement** (which
  convention or check this decision creates or changes), and review date.
- The workflow is enforced by the skill: criteria and options are agreed *before* scoring, so the
  weighting can't be fitted after the fact to justify a favorite.
- Research steps (live versions, licences, pricing, community health) are done live, never from
  model memory ("verified live").

### 3.3 Specs (executable design specs)
- Structured Markdown with a YAML header, made of **numbered clauses**:
  - Requirements in EARS form (`REQ-ORD-004: When a payment fails, the system shall …`).
  - Acceptance scenarios in Given/When/Then, each citing the REQ IDs it covers.
  - Interfaces as real contracts (OpenAPI / JSON Schema / TypeScript types), not prose.
  - Constraints that point to conventions and decisions by ID.
- **Size budget.** A spec over N clauses must be split. This is the defence against
  review-fatigue specs, the main criticism of spec-driven development (SDD) tools.

### 3.4 Checks (what makes a spec "executable")
Levels, cheapest first:
1. **Well-formed:** schema-valid headers, unique IDs, no dangling references.
2. **Consistent:** spec uses only `adopt` / `trial` conventions or cites a Decision that overrides.
3. **Traced:** every REQ has ≥1 scenario; every scenario has ≥1 test in the target repo tagged
   with its ID (`// covers: REQ-ORD-004`). Coverage report lists the gaps.
4. **Conformant:** convention checks run against the target repo (dependency allowlist,
   architecture rules).
5. **Holdout (later):** scenarios compiled into tests that live *outside* the implementing agent's
   workspace; the factory runs them against the build.

### 3.5 Spec packet (the output)
One self-contained file per feature: the spec + the conventions and decisions it relies on + the
check commands + the definition of done. That is the handoff to a factory run (or to a
collaborator). Same idea as the deckless bundle: one file, no repo spelunking required.

### 3.6 What we take from prior art (and what we refuse)

| Take | From | Why |
|---|---|---|
| Living specs per capability, plus **change deltas** (ADDED / MODIFIED / REMOVED) that merge on archive | OpenSpec | Best answer so far to specs drifting from code; reviewers read a small delta, not a document |
| Fixed project-wide files (product / structure / tech) | Kiro steering, Spec Kit constitution, Conductor | Where conventions live |
| EARS requirements → correctness properties → property-based tests, each linked to its REQ | Kiro | The clearest existing path from spec to executable check |
| Radar kept **as data** that also generates the dependency allowlist | build-your-own-radar | One source of truth, enforced by lint |
| MADR sections + schema-checked front-matter; **every ADR names the rule that enforces it** | MADR, log4brains, fitness functions | ADRs without enforcement become archaeology |
| Light and heavy tracks (brief only vs full spec) | BMAD Quick Flow | Small changes shouldn't pay the full ceremony |

Refuse: a growing constitution (Radar, Apr 2026: degrades context), generated task lists longer than
the code (Scott Logic's Spec Kit run produced 2,067 lines of tasks), and "spec as source" (code is
regenerated from the spec, as Tessl does). Formal methods (Quint/TLA+) only for genuinely concurrent parts.

## 4. Interaction model

- Driven from your coding agent (Claude Code or Antigravity today), pointed at a target project
  (`--target ../my-project`).
- `COMMANDS.md` phrases, e.g.:
  - "Decide <question> for <project>. Propose criteria and options first."
  - "Spec <feature> for <project>. Outline the clauses before writing."
  - "Check <spec> against <project> and show me the gaps."
  - "Build a packet for <spec>."
  - "What does our radar say about <tech>?"
- Deterministic tooling is a small CLI (`roux check`, `roux trace`, `roux packet`), no model calls,
  so it costs zero quota and runs in hooks and CI.

## 5. How it proves out Gumbo (the factory)

The engine is built *by* the factory loop, and grows to *feed* it:

| Factory level | First form on this project |
|---|---|
| 0. Repo setup | CLAUDE.md/AGENTS.md map, `skills/`, hooks blocking test-skipping and lint overrides, `roux check` in a hook |
| 1. Task list | GitHub Issues with a spec template + `approved` label |
| 2. Dispatcher | Script: approved issue → worktree → bounded `claude -p` run → our checks → PR with evidence |
| 3. Independent checks | Scripted gates, then a separate reviewer that sees only the spec and the diff (see §6) |
| 4. Risk tiers | Docs/skills/conventions changes fast-track; the CLI's core and CI need a human |
| 5. Tracking | One JSON record per run: issue, attempts, quota window used, judge verdict, rework at 14 days |

**Bootstrap:** the first spec the engine checks is its own. Once `roux check` exists, the engine's
own `specs/` must pass it.

**Comparison case:** a collaborator's Gas City fleet is the heavyweight, high-spend version (orchestrator +
model mix + 24/7 heartbeat). This is the lightweight one. Same problems, opposite budget, so it's a
real comparison, not a toy.

## 6. Engines and quota

Research as of 2026-12-04. Re-check before relying on it; both vendors changed these rules in 2026.

### 6.1 Claude (Max plan, each person their own)
- `claude -p` and the Agent SDK **draw from normal plan limits** when signed in with the plan.
  The separate "Agent SDK credit" announced for June 15 was paused.
- Max also now includes **$100/mo of API credit**, usable only with a Console API key linked to the
  plan (Pro gets none). Not extra cost, but a separate pool. Candidate use: `--bare` judge runs,
  so reviewing doesn't eat interactive quota. Runs simply stop when it's exhausted; never billed.
- **GitHub Actions:** `claude setup-token` → `CLAUDE_CODE_OAUTH_TOKEN` runs `claude-code-action` on
  the subscription. The token is tied to whoever made it; don't share it across people.
- **Cloud sessions and cloud scheduled tasks** run on plan quota, can push `claude/` branches and
  open PRs on GitHub. Scheduled tasks: minimum 1-hour interval, research preview.
- **Terms:** a personal script calling the unmodified `claude` binary on your own repos is fine.
  Not fine: one person's plan serving the other, or round-the-clock use far past "ordinary,
  individual usage". A Team plan would put us under commercial terms (cleaner) but adds no capacity.

### 6.2 Antigravity (Google AI Ultra $100/mo)
- 5× Pro quota, 5-hour refresh plus weekly cap; no published numbers. Models: Gemini 4 family,
  **and Claude Sonnet 5.5 / Opus 5.5**. So the plan is also a second, separate pool of Claude quota.
- `agy -p --output-format json` (with `--json-schema` for structured verdicts) is the integration
  point. No `--allowedTools`; permissions live in `settings.json` allow rules; `--mode plan` for
  read-only. Reads **AGENTS.md** and `.agents/skills/*/SKILL.md`, not CLAUDE.md.
- **Terms (current):** headless `agy -p` and "calling it as a tool or subagent from another
  harness" are explicitly permitted. Banned: putting its OAuth tokens in third-party software,
  using it as a raw model proxy, pooling entitlements across people.
- Known issue to test first: reports of `-p` hanging or printing nothing without a TTY.
- Antigravity's own Remote Agents and Scheduled Automations (Jules' apparent successor) are rolling
  out; using its own scheduler is the safest route for unattended Gemini runs.

### 6.3 Roles
| Role | Engine | Why |
|---|---|---|
| Author (implement a spec) | Claude Code, Max quota | Primary; best fit with our skills/hooks |
| Scope judge (spec + diff only) | `agy -p` with Gemini, `--mode plan` | Different model family, different quota pool, judge can't edit |
| Decision research second opinion | `agy -p` with Gemini | Independent view on stack choices |
| Occasional best-of-2 | Claude vs Antigravity on the same spec | Experiment only, not routine |
| Unattended nightly | Claude cloud scheduled task | Supported, plan quota, opens PRs |

### 6.4 Tested (2026-12-04, agy 1.5.24, Windows 11)
- `agy -p` from a non-TTY subprocess (stdin `/dev/null`): **works**. Clean JSON on stdout, exit 0.
  The reported hang did not reproduce.
- `agy models` lists Gemini 4 (Neon / Carbon / Hydrogen, effort-suffixed) **and Claude Opus 5.5 /
  Sonnet 5.5**. `agy usage` prints remaining quota as tab-separated lines with **separate buckets**:
  "Gemini Models" and "Claude and GPT models", each 5-hour + weekly. That's machine-readable
  telemetry for free.
- **Scope-judge test:** spec + diff inline in the prompt, `--mode plan`, `--json-schema`. Both
  `gemini-4-neon-medium` (19 s) and `claude-sonnet-5-5-medium` (13 s) correctly **vetoed** a diff that
  fixed the bug but added an unrequested `mul()`. Valid structured verdict from both.
- `--mode plan` blocked an edit request (file unchanged; `denied_actions: [Bash]`).
- **Gotcha:** when a needed action is denied, the run stops early and **still reports
  `status: SUCCESS`, exit 0**, with no structured verdict. Rule: the dispatcher validates the verdict
  against the schema itself, and "no valid verdict" = veto/retry, never pass. Feed the judge
  everything inline so it needs no tools.

**Implication for repo layout:** see §6.5.

### 6.5 Agentic AI Foundation (Linux Foundation): what we adopt
AAIF (est. Dec 2025) hosts 10 projects: MCP, goose, AGENTS.md, A2A, agentgateway, Agent Router,
Agent Skills, Open Responses, OpenEnv, OpenSandbox. Most are irrelevant at our size.

- **Adopt: Agent Skills spec** for the engine's skills. Only the spec's frontmatter fields
  (`name` = folder name, `description`, optional `license` / `compatibility` / `metadata` /
  `allowed-tools`), bodies < 500 lines, validated in `roux check` (`skills-ref validate`).
  Canonical copy in **`.agents/skills/`** (what agy reads), synced to `.claude/skills/` (what Claude
  Code documents) by the check CLI, failing on drift. Copy, not symlink (Windows).
- **Adopt: AGENTS.md** as the one rules file at the **repo root** (Antigravity ignores
  subfolder AGENTS.md below the workspace; Claude Code loads them lazily). `CLAUDE.md` = `@AGENTS.md`.
  Note: Claude Code reads AGENTS.md natively *only when no CLAUDE.md exists*, so the import is
  the reliable form. AGENTS.md still has no versioned spec.
- **Adopt if we expose tools: MCP 2026-07-28** (stateless core; avoid deprecated HTTP+SSE).
- **Watch:** OpenSandbox (Docker sandbox per trial, has a Claude Code example and an MCP server) as
  a future holdout runner; Windows support undocumented. The Identity & Trust and Observability
  working groups (no specs yet).
- **Ignore for now:** OpenEnv (RL training), Open Responses (API-level), A2A, agentgateway,
  Agent Router, goose.

## 7. Non-goals (v0)

- No orchestrator agent, no swarms, no 24/7 heartbeat.
- No hosted service, database or web app. Files in git + a CLI + skills.
- No formal methods (TLA+/Alloy) beyond a pointer for later.
- No shared compute pool across people.

## 8. Layering: engine, presets, project overlays

firstroux is public and holds **no project's opinions about itself**. Opinions come in layers, like
shareable lint configs:

| Layer | What it holds | Where it lives |
|---|---|---|
| 1. Engine | `roux` CLI, skills, schemas, templates, packet builder | this repo |
| 2. Preset | A named, opinionated default stack and rules (e.g. `noladev`) | `presets/` here, or its own repo |
| 3. Project overlay | `conventions.yaml` with `extends: <preset>`, plus that project's decisions and specs | inside each project's own repo, with that project's visibility |

Decisions and specs live **with the code they describe**, because that is where the checks run and
where Gumbo's agents work. The engine is installed into a project (eventually as a plugin for each
supported agent), and the engine's own `specs/` is the first project it manages.

## 9. Gumbo naming (working)

- **Gumbo**: the factory as a whole.
- **firstroux**: the spec engine; nothing goes in the pot before the roux.
- **lagniappe check**: the scope judge. A diff that adds something the spec didn't ask for gets
  vetoed: *no lagniappe*.

## 10. Open questions

- CLI language (TypeScript/Node to match deckless, or Python).
- The first real target project and decision/spec to dogfood on.
- What "primetime" means for our spec opinions: the format rules a spec must pass before an agent
  may implement it.
