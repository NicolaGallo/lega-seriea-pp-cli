# Lega Serie A CLI

**Every Serie A stat powered by Deltatre Sport Data Platform provides live score, and advanced metric from the official source — no API key required.**

`lega-seriea-pp-cli` talks directly to the same Deltatre Sport Data Platform that powers legaseriea.it — 86 endpoints, zero authentication. Get live scores, standings, player stats, match formations, VAR decisions, and tournament simulations in one CLI with offline caching and agent-native JSON output.

Learn more at [legaseriea.it](https://www.legaseriea.it).

## Install

### Go (recommended)

```bash
go install github.com/NicolaGallo/lega-seriea-pp-cli/cmd/lega-seriea-pp-cli@latest
```

Requires Go 1.21+. The binary lands in `$GOPATH/bin` (usually `~/go/bin`). Make sure that's on your `$PATH`.

### From source

```bash
git clone https://github.com/NicolaGallo/lega-seriea-pp-cli
cd lega-seriea-pp-cli
go install ./cmd/lega-seriea-pp-cli/
```

### Verify

```bash
lega-seriea-pp-cli doctor
```

## Use with Claude Code

Install the skill and agents with one command:

```bash
curl -fsSL https://raw.githubusercontent.com/NicolaGallo/pp-ilga11o-marketplace/main/install.sh | bash
```

This installs the `pp-lega-seriea` skill and four agents (`serie-a-analyst`, `serie-a-scout`, `serie-a-reporter`, `serie-a-predictor`) via [pp-ilga11o-marketplace](https://github.com/NicolaGallo/pp-ilga11o-marketplace). Requires Node ≥18.

Once installed, ask Claude in natural language:

- _"classifica serie a"_
- _"chi può ancora vincere lo scudetto?"_
- _"top 10 marcatori questa stagione"_
- _"forma dell'inter nelle ultime 5 partite"_
- _"prossimi match di serie a con orari"_

Claude runs the right command automatically with `--agent` and returns the answer.

![Claude Code skill invocation](img/image_1.png)

![Serie A standings — Giornata 36, 2025/26](img/image_2.png)

### MCP server (advanced)

To register this CLI as an MCP server in Claude Code instead:

```bash
go install github.com/NicolaGallo/lega-seriea-pp-cli/cmd/lega-seriea-pp-mcp@latest
claude mcp add lega-seriea -- lega-seriea-pp-mcp
```

Verify: `claude mcp list`

## Quick Start

```bash
# Current standings with points, W/D/L, GF/GA
lega-seriea-pp-cli standings

# Top 10 scorers this season
lega-seriea-pp-cli scorers --top 10

# Live matches or current round
lega-seriea-pp-cli matches --live

# Matches for a specific matchday
lega-seriea-pp-cli matches --matchday 37

# Which teams can still win the Scudetto
lega-seriea-pp-cli title-race --json

# Best fantasy XI based on goals + assists
lega-seriea-pp-cli fantasy

# Full matchday digest for AI agents
lega-seriea-pp-cli digest --agent
```

## Unique Features

These capabilities aren't available in any other tool for this API.

### title-race

Calculates which teams can still win the Scudetto based on remaining fixtures and current standings.

```bash
lega-seriea-pp-cli title-race --json
```

### fantasy

Selects the best Serie A XI for fantasy football using a weighted goals + assists score.

```bash
lega-seriea-pp-cli fantasy --budget 100 --json
```

### form

A team's recent form: W/D/L, goals scored/conceded, and advanced stats over the last N matches.

```bash
lega-seriea-pp-cli form --team inter --last 5 --agent
lega-seriea-pp-cli form --team napoli --last 10 --json
```

### derby

Head-to-head between two clubs this season: all matches, goals, and results.

```bash
lega-seriea-pp-cli derby --team-a inter --team-b milan --json
lega-seriea-pp-cli derby --team-a juventus --team-b napoli --agent
```

### upsets

Find matches where the lower-ranked team beat the higher-ranked opponent.

```bash
lega-seriea-pp-cli upsets --json
lega-seriea-pp-cli upsets --matchday 30 --json
```

### scudetto

Championship probability based on tournament simulation + current standings.

```bash
lega-seriea-pp-cli scudetto --json
```

### digest

Complete matchday digest: results, scorers, standings, VAR events — one command.

```bash
lega-seriea-pp-cli digest --agent
```

## Match Analysis

```bash
# First get a match ID
lega-seriea-pp-cli matches --matchday 37 --json

# Then use match subcommands:
lega-seriea-pp-cli match facts <matchId>
lega-seriea-pp-cli match lineups <matchId>
lega-seriea-pp-cli match shotmap <matchId>
lega-seriea-pp-cli match var <matchId>
lega-seriea-pp-cli match winprob <matchId>
lega-seriea-pp-cli match momentum <matchId>
lega-seriea-pp-cli match formation <matchId>
lega-seriea-pp-cli match feed <matchId>
lega-seriea-pp-cli match playerstats <matchId>
lega-seriea-pp-cli match preview <matchId>
```

## Team Info

```bash
# Get team IDs
lega-seriea-pp-cli teams --json

# Then:
lega-seriea-pp-cli team stats <teamId>
lega-seriea-pp-cli team roster <teamId>
lega-seriea-pp-cli team coaches <teamId>
lega-seriea-pp-cli team goals
lega-seriea-pp-cli team advanced
lega-seriea-pp-cli team compare <teamIdA> --vs <teamIdB>
```

## Output Formats

```bash
# Human-readable table (default in terminal)
lega-seriea-pp-cli standings

# JSON for scripting and agents
lega-seriea-pp-cli standings --json

# Filter to specific fields
lega-seriea-pp-cli scorers --json --select name,goals,assists

# Dry run — show the request without sending
lega-seriea-pp-cli standings --dry-run

# Agent mode — JSON + compact + no prompts in one flag
lega-seriea-pp-cli standings --agent
```

## Agent Usage

This CLI is designed for AI agent consumption:

- **Non-interactive** — never prompts, every input is a flag
- **Pipeable** — `--json` output to stdout, errors to stderr
- **Filterable** — `--select id,name` returns only the fields you need
- **Previewable** — `--dry-run` shows the request without sending
- **Read-only** — no create, update, delete, or mutating operations
- **Offline-friendly** — can use local SQLite store after `sync`

Exit codes: `0` success, `2` usage error, `3` not found, `5` API error, `7` rate limited, `10` config error.

## Authentication

No authentication required. The Deltatre SDP API is public for the `serie-a` project.

## Health Check

```bash
lega-seriea-pp-cli doctor
```

## Troubleshooting

- **Empty standings or matches** — Run `lega-seriea-pp-cli seasons` to confirm the current season ID
- **Match ID not found** — IDs have format `serie-a::Football_Match::...`. Use `lega-seriea-pp-cli matches --matchday N` to get valid IDs
- **xG endpoint returns null rankings** — xG data requires at least 5 matches played; try a past season with `--season <id>`
- **Command not found after install** — Make sure `$GOPATH/bin` (usually `~/go/bin`) is on your `$PATH`

---

Generated by [CLI Printing Press](https://printingpress.dev)
