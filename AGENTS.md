# firstroux: agent instructions

firstroux is Roux, Gumbo's spec engine: stack decisions and executable design specs, driven from a
coding agent. Status: early; `roux check`, `roux packet` and `roux tasks` work. Start with [docs/CONCEPT.md](docs/CONCEPT.md)
and the format spec, [specs/roux-formats.md](specs/roux-formats.md). Gumbo's shared rules
for engines and platforms are in the [Gumbo repo](https://github.com/Noladev/gumbo/blob/main/docs/ENGINES.md).

## Build and check

```sh
go vet ./... && go test ./...
go run ./cmd/roux check --trace .     # Roux checks its own spec; every requirement needs a test
go run github.com/Noladev/gumbo/cmd/gumbo@<commit in ci.yml> pack --src plugin --out plugins/roux
```

- `.gumbo/checks` lists the checks `gumbo dispatch` runs (and locks) when an agent builds a spec here.
- `plugin/` is the one source for the plugin; `plugins/roux/` is generated. Edit the source, then
  pack. CI fails if the generated folder is stale.
- Tests name the requirements they cover in a comment (`// covers REQ-FMT-001`). Fixtures write
  made-up IDs as `R#AREA-NNN` so the trace doesn't count them.

## Rules

- **Engine-neutral.** Everything must work from Claude Code and Antigravity alike; don't write
  instructions or files only one of them reads.
- **Every platform.** macOS, Linux and Windows, on x86_64 and ARM. Tooling is Go, like the rest of Gumbo.
- **Specs stay small.** Roux exists partly to fight review-fatigue specs; its own specs obey the
  size caps it will enforce.
- **Public repo hygiene.** No collaborator names, private project details, local paths, emails or
  account usage numbers anywhere in the repo or commit messages.
