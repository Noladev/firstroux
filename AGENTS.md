# firstroux: agent instructions

firstroux is Roux, Gumbo's spec engine: stack decisions and executable design specs, driven from a
coding agent. Status: concept. Start with [docs/CONCEPT.md](docs/CONCEPT.md). Gumbo's shared rules
for engines and platforms are in the [Gumbo repo](https://github.com/Noladev/gumbo/blob/main/docs/ENGINES.md).

## Rules

- **Engine-neutral.** Everything must work from Claude Code and Antigravity alike; don't write
  instructions or files only one of them reads.
- **Every platform.** macOS, Linux and Windows. Tooling will be Go, like the rest of Gumbo.
- **Specs stay small.** Roux exists partly to fight review-fatigue specs; its own specs obey the
  size caps it will enforce.
- **Public repo hygiene.** No collaborator names, private project details, local paths, emails or
  account usage numbers anywhere in the repo or commit messages.
