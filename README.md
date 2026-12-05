# firstroux

*First, you make a roux.*

Every Louisiana dish starts with one, and every build should start with the spec. **firstroux** is
a spec engine you drive from your coding agent: [Claude Code](https://claude.com/claude-code) and
[Antigravity](https://antigravity.google) today, others to come. It helps you make
tech-stack decisions against explicit criteria and turns designs into **executable specs**: specs
whose claims a script can check, instead of prose that drifts.

It's the first ingredient of **[Gumbo](https://github.com/Noladev/gumbo)**, a right-sized software factory for small teams that runs on
the coding-agent subscriptions you already pay for, not per-token APIs.

> **Status: concept.** Nothing is built yet. Start with [docs/CONCEPT.md](docs/CONCEPT.md).
> We're building this in public, factory runs and all.

## The idea in one table

| Object | What it is | What makes it executable |
|---|---|---|
| **Conventions** | Your approved stack and rules, layered (engine → preset → project) | Generates the dependency allowlist and architecture lint |
| **Decisions** | Stack and design choices with weighted criteria, set *before* scoring | Each one names the rule that enforces it |
| **Specs** | Numbered requirements, scenarios and real contracts (OpenAPI / JSON Schema) | `roux check`: schema, IDs, requirement-to-test tracing, conformance |
| **Spec packets** | One self-contained file per feature | The handoff to an agent, a teammate, or Gumbo |

## License

[Apache-2.0](LICENSE)
