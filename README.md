# meta-cc

[![CI](https://github.com/yaleh/meta-cc/actions/workflows/ci.yml/badge.svg)](https://github.com/yaleh/meta-cc/actions)
[![License](https://img.shields.io/github/license/yaleh/meta-cc)](LICENSE)
[![Release](https://img.shields.io/github/v/release/yaleh/meta-cc)](https://github.com/yaleh/meta-cc/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/yaleh/meta-cc)](go.mod)
[![Host Support](https://img.shields.io/badge/Hosts-Claude_Code%20%2B%20Codex%20%2B%20agy%20%2B%20CodeBuddy-blue)](https://github.com/yaleh/meta-cc)

**Meta-cognition tool for Claude Code, Codex, Google Antigravity (agy), and CodeBuddy** - Analyze session history, detect patterns, optimize workflows. 18 MCP tools.

> **Note**: Skills and agents from previous versions have been moved to [yaleh/baime](https://github.com/yaleh/baime). meta-cc 3.0.0 focuses exclusively on session history analysis via MCP tools.

---

## What is meta-cc?

meta-cc helps you understand and improve your Claude Code, Codex, Google
Antigravity (`agy`), and CodeBuddy workflows through:

- **Autonomous analysis** - Claude Code, Codex, agy, or CodeBuddy can query session data via MCP tools
- **18 MCP tools** - Error analysis, quality scanning, work patterns, timelines, bug detection, edit sequence analysis, and more
- **Prompt library** - Save, search, and reuse optimized prompts with Claude Code slash commands or Codex/agy/CodeBuddy skills

**Native host integrations** - Claude Code marketplace/archive support, Codex
plugin and skills packaging, agy MCP configuration plus a native agy plugin
(MCP server and the three prompt-library skills; agy plugins have no slash
commands), and CodeBuddy MCP registration with a pinned `META_CC_HOST=codebuddy`.

---

## Quick Install

### Method 1: Claude Code Plugin Marketplace (Recommended for Claude Code)

Requires **Node.js >= 18** — the plugin uses it to bootstrap the MCP binary on first start.

```bash
/plugin marketplace add yaleh/meta-cc
/plugin install meta-cc
```

Restart Claude Code. On the first MCP start the plugin's launcher
(`scripts/launch-mcp.js`) resolves the `meta-cc-mcp` binary for your platform
(linux/darwin/windows × x64/arm64), downloads it from the GitHub release that
matches the plugin version, **verifies its SHA-256 against the release's
`checksums.txt`**, and caches it in
`${CLAUDE_PLUGIN_DATA}/mcp-bin/v<version>/<platform>/`. Later starts — and
plugin updates that keep the same version — reuse that cached binary without
touching the network.

If the download 404s, the platform is unsupported, the network is down, or the
checksum does not match, the launcher prints one actionable error line and exits
**without executing anything**. To run offline (or to pin your own build), set
`META_CC_MCP_BINARY=/absolute/path/to/meta-cc-mcp`; the launcher execs it
directly. Release-archive installs (Method 2) still ship the binary in `bin/`,
which the launcher prefers, so they never download.

The meta-cc plugin includes:
- **3 Slash Commands** - `/prompt-find`, `/prompt-list`, `/prompt-show` for prompt library management
- **18 MCP Tools** - Session data analysis with consolidated query and two-stage architecture

### Method 2: Archive Install (Claude Code + Codex)

**Full install** (MCP server + Claude Code commands + Codex skills):

```bash
# Linux/macOS (one-liner)
curl -L https://github.com/yaleh/meta-cc/releases/latest/download/meta-cc-plugin-linux-amd64.tar.gz | tar xz
cd meta-cc-plugin-linux-amd64
./install.sh
```

The archive installer copies the binary and integration files, installs Claude Code commands under `~/.claude/commands/`, installs Codex skills under `~/.codex/skills/`, and merges the Claude Code MCP server configuration into `~/.claude/mcp.json`. Codex users get plugin metadata under `~/.codex/plugins/meta-cc/` with bundled `.codex-plugin/plugin.json` and `.codex-mcp.json`.

**Prompt-library commands/skills only** (no binary required, any platform):

```bash
curl -L https://github.com/yaleh/meta-cc/releases/latest/download/meta-cc-skills-latest.tar.gz | tar xz
cd meta-cc-skills-*/
./install-skills.sh
```

Use `INSTALL_CLAUDE=0` or `INSTALL_CODEX=0` to install one host only.

### Method 3: Codex Plugin Marketplace (Recommended for Codex CLI 0.145+)

```bash
codex plugin marketplace add .   # from an extracted release archive, or a git checkout of this repo
codex plugin add meta-cc@meta-cc-marketplace
```

Verify with `codex plugin list --json` and `codex mcp list` (expect exactly
one `meta-cc` entry), then **start a new Codex session** — a running
session cannot hot-load a plugin installed after it started. For the
minimal MCP-only fallback (`codex mcp add`), upgrade/uninstall flows, and
troubleshooting duplicate registrations, see
[Installation Guide: Method 1b](docs/tutorials/installation.md#method-1b-codex-plugin-marketplace-preferred-for-codex-cli-0145).

**MCP server binary only** (for CI/Docker/PATH installs):

```bash
# Download the bare binary for your platform, e.g. Linux amd64:
curl -LO https://github.com/yaleh/meta-cc/releases/latest/download/meta-cc-mcp-linux-amd64
chmod +x meta-cc-mcp-linux-amd64
INSTALL_DIR=~/.local/bin bash scripts/install/install-mcp.sh meta-cc-mcp-linux-amd64
```

**Other platforms**: See [Installation Guide](docs/tutorials/installation.md) for macOS (Apple Silicon), Windows, and manual installation.

### Method 4: Google Antigravity (agy)

Use agy's documented MCP configuration with `META_CC_HOST=agy` pinned on the
server process:

```bash
# user scope: $HOME/.gemini/config/mcp_config.json (every agy session)
./scripts/install/install-agy-mcp.sh

# verify without writing anything
./scripts/install/test-agy-mcp.sh
```

`--scope workspace` writes `<workspace>/.agents/mcp_config.json` instead, and
`--scope plugin` installs a native agy plugin (MCP server + the three
prompt-library skills — agy plugins have no slash commands). The installer
merges atomically and preserves unrelated servers and unknown keys; uninstall
removes only the managed entry. Full options, the session-support boundary, and
the end-to-end acceptance command are in
[Installing meta-cc for agy and CodeBuddy](docs/guides/installation.md).

### Method 5: CodeBuddy

CodeBuddy reads stdio MCP servers from `$HOME/.codebuddy/.mcp.json`. Register
meta-cc with `META_CC_HOST=codebuddy` pinned on the server process so an omitted
`provider` resolves to CodeBuddy history instead of the standalone `claude`
fallback:

```bash
# user scope: $HOME/.codebuddy/.mcp.json (every CodeBuddy session)
./scripts/install/install-codebuddy-mcp.sh

# verify the registration and packaging contract without touching user config
./scripts/install/test-codebuddy-mcp.sh

# optional: drive a real CodeBuddy session over a throwaway config
META_CC_MCP_BINARY=/path/to/meta-cc-mcp ./scripts/install/test-codebuddy-mcp.sh --live
```

The installer writes the managed row
`{"type":"stdio","command":"node","args":["<launcher>"],"env":{"META_CC_HOST":"codebuddy"}}`
atomically and idempotently, preserves unrelated servers, unknown top-level
keys, and extra fields a user added to the row, and removes `meta-cc` from
`disabledMcpServers`. Uninstall removes only that row and its
`disabledMcpServers` entry. Launcher and server diagnostics stay on stderr, so
CodeBuddy's strict stdio client never receives a non-JSON stdout line.

**Plugin boundary**: CodeBuddy's plugin packaging (`~/.codebuddy/plugins/`,
`known_marketplaces.json`, `.codebuddy-plugin/`) is host-specific and has no
published contract for registering a locally built plugin, so meta-cc ships no
`.codebuddy-plugin/` assets and the installer has no `--scope plugin`.
`plugin-src/.codebuddy-mcp.json` is the plugin-relative registration template
for when that mechanism is confirmed.

The single reproducible acceptance entry point for the whole CodeBuddy
capability (MCP registration, provider listing/reading, token/model metadata,
project boundary, installer/uninstaller, release consistency) is:

```bash
bash scripts/codebuddy-support-acceptance.sh          # offline arm
META_CC_CODEBUDDY_LIVE_TEST=1 bash scripts/codebuddy-support-acceptance.sh --cwd "$PWD"
```

### Verify Installation

In Claude Code, Codex, agy, or CodeBuddy, ask naturally:

```
"Show me all Bash errors in this project"
"Which tools do I use most often?"
"Find user messages mentioning 'refactor'"
```

**Troubleshooting**: See [Installation Guide](docs/tutorials/installation.md#troubleshooting) for common issues.

---

## Quick Start

### Autonomous Analysis (MCP)

Ask Claude Code or Codex naturally - MCP tools are invoked automatically:

```
"Show me all Bash errors in this project"
"Find user messages mentioning 'refactor'"
"Which tools do I use most often?"
"Scan session quality and show me scores"
"Show my work patterns and peak hours"
"Find bug fix pairs in my session"
```

**18 MCP tools: consolidated query tools, two-stage jq, and analysis tools**:

```javascript
// Session discovery - metadata-first: list sessions without loading turn content
query_sessions({limit: 10})                              // what sessions exist in this project
// Discovery-to-content: target one discovered session by exact ID
query_session_content({role: "user", session_id: "<id from query_sessions>"})

// Consolidated query tools - cover the most common access patterns
query_session_signals({type: "errors", limit: 10})       // tool execution errors
query_session_signals({type: "tokens", stats_first: true}) // token usage stats
query_session_content({role: "user", pattern: "refactor"}) // user messages
query_session_content({role: "tool", block_type: "tool_use"}) // tool calls with context
query_file_activity({type: "snapshots"})                  // file history
query_turn_cost({scope: "session"})                       // per-turn wall time, repeated commands, unmeasured model time

// Two-stage jq - maximum flexibility for power users
const dir = get_session_directory({scope: "project"})
execute_stage2_query({
  files: dir.files,
  filter: 'select(.type == "assistant")',
  transform: '{timestamp, usage: .message.usage}'
})

// Analysis tools - aggregate and detect patterns
analyze_errors({})          // Aggregate errors by tool and type; result includes data_source field
quality_scan({})            // Compute error/retry/diversity scores
get_work_patterns({})       // Hourly activity and context switches
get_timeline({})            // Chronological session events
analyze_bugs({})            // Error-fix pairs and recurring patterns
get_tech_debt({})           // TODO/FIXME markers and unresolved errors
query_edit_sequences({files: ["/path/to/file.go"]})  // File edit/read patterns, docRole, co-accessed docs
get_session_metadata({})    // JSONL schema, file info, and query templates
```

**Key Features**:
- **Claude Code + Codex + agy + CodeBuddy support**: Reads Claude transcripts from `~/.claude/projects/`, Codex conversations from the highest-compatible `state_N.sqlite` under the canonical Codex root (`META_CC_CODEX_ROOT` → `CODEX_HOME` → `~/.codex`) plus rollout JSONL files, agy transcripts/summaries from `~/.gemini/antigravity-cli/` (`META_CC_AGY_ROOT` overrides the root), and CodeBuddy transcripts from `~/.codebuddy/projects/` (`META_CC_CODEBUDDY_ROOT` overrides the root)
- **Provider-aware normalization**: Use `provider: "claude" | "codex" | "agy" | "codebuddy" | "all"` on query and analysis tools; omitted `provider` resolves to the host that launched the MCP server (`claude` for standalone installs, `agy` when the packaged agy manifest injects `META_CC_HOST=agy`, `codebuddy` when the CodeBuddy registration injects `META_CC_HOST=codebuddy`). Codex `response_item`, `event_msg`, function/custom tool calls, tool outputs, and token counts are normalized through the same MCP surface; agy `USER_INPUT` / `PLANNER_RESPONSE` / `GENERIC` / `ERROR_MESSAGE` transcript steps are normalized into the same messages, tool calls, and tool results; CodeBuddy `message` / `reasoning` / `function_call` / `function_call_result` records are normalized the same way, with `providerData` token usage deduped per model step
- **Hybrid Output Mode**: Auto-switches between inline (<8KB) and file_ref (≥8KB); can override with `output_mode` parameter
- **jq Integration**: Native jq filtering for complex queries; warns when a transform produces all-null results
- **Time Filtering**: `since`/`until` (RFC3339) on all `query_session_content` roles, all `query_session_signals` types, and `get_timeline`; `query_sessions` filters with `created_since`/`created_until`
- **No Limits by Default**: Returns all results, relies on hybrid mode
- **data_source field**: All six analysis tools label results as `measured` (from session data) or `estimated` so callers know data provenance
- **18 Tools**: 1 session discovery + 4 consolidated query + 5 two-stage (directory/inspect/stage2/metadata/edit-sequences) + 7 analysis + 1 cleanup

**Resources**:
- [MCP Query Tools Reference](docs/guides/mcp-query-tools.md) - Complete tool documentation (authoritative query reference)
- [Two-Stage Query Guide](docs/guides/two-stage-query-guide.md) - Custom jq workflows over selected session files
- [Codex History Model](docs/reference/codex-history-model.md) - Codex provider reference (lineage, archiving, pagination)
- [Codex App-Server Backend](docs/reference/codex-app-server.md) - Codex history backend modes (`auto`/`app_server`/`files`)
- [agy History Model](docs/reference/agy-history-model.md) - agy provider reference (store layout, version gates, privacy)
- [Local FTS Index](docs/reference/fts-index.md) - Internal index that accelerates project content queries (no standalone tool)

### Prompt Library (Slash Commands / Codex Skills)

Save and reuse your best prompts with 3 built-in Claude Code slash commands or Codex skills:

```bash
/prompt-find phase execution      # Search by keywords
/prompt-list sort=usage           # Browse all (sorted by use)
/prompt-show phase-execution-001  # View full prompt details
```

---

## Documentation

### Getting Started

- **[Installation Guide](docs/tutorials/installation.md)** - Detailed setup for all platforms
- **[Installing for agy and CodeBuddy](docs/guides/installation.md)** - MCP scopes, verification, upgrades, uninstall
- **[Development Channel](docs/guides/dev-channel.md)** - Run a HEAD build on any host, and roll back to the official channel
- **[Quick Start Tutorial](docs/tutorials/examples.md)** - Step-by-step examples
- **[Troubleshooting](docs/guides/troubleshooting.md)** - Common issues and solutions

### Integration

- **[MCP Guide](docs/guides/mcp.md)** - Complete MCP tool reference (18 tools)
- **[Integration Guide](docs/guides/integration.md)** - MCP and Slash Commands
- **[MCP Query Tools Reference](docs/guides/mcp-query-tools.md)** - Consolidated query tools, two-stage jq, hybrid output
- **[Two-Stage Query Guide](docs/guides/two-stage-query-guide.md)** - File selection plus custom jq

### Advanced

- **[JSONL Reference](docs/reference/jsonl.md)** - Output format and jq patterns
- **[Feature Overview](docs/reference/features.md)** - Advanced features and capabilities
- **[Codex History Model](docs/reference/codex-history-model.md)** - Codex lineage, archives, pagination
- **[Codex App-Server Backend](docs/reference/codex-app-server.md)** - Codex backend modes and fallback
- **[agy History Model](docs/reference/agy-history-model.md)** - agy store layout, provider boundary, version gates, privacy
- **[agy Integration Contract](docs/guides/integration.md#google-antigravity-agy-integration-contract)** - Measured agy MCP/session behaviour and unknowns
- **[Local FTS Index](docs/reference/fts-index.md)** - Internal query-acceleration index (DIR-031)

### Development

- **[Contributing Guide](CONTRIBUTING.md)** - Development workflow and guidelines
- **Codex development**: run `make dev-codex` to use this checkout's MCP and skills in this project while retaining user-scope installs elsewhere. See [development setup](docs/guides/integration.md#developing-meta-cc-itself-in-codex).
- **[Code of Conduct](CODE_OF_CONDUCT.md)** - Community standards

### Host Notes

- **[CLAUDE.md](CLAUDE.md)** - Project instructions for Claude Code development
- **[Design Principles](docs/core/principles.md)** - Core constraints and architecture
- **[Implementation Plan](docs/core/plan.md)** - Development roadmap
- Codex integration uses `plugin-src/.codex-plugin/plugin.json`, `plugin-src/.codex-mcp.json`, and `plugin-src/skills/*/SKILL.md`
- agy integration uses `plugin-src/.antigravity-plugin/plugin.json`, `plugin-src/mcp_config.json`, and `plugin-src/scripts/launch-mcp.js`; agy plugins ship skills only (no slash commands)

**Complete documentation map**: [DOCUMENTATION_MAP.md](docs/DOCUMENTATION_MAP.md)

---

## Key Features

- **18 MCP tools** - Autonomous session data analysis: 1 session discovery + 4 consolidated query + 5 two-stage + 7 analysis + 1 cleanup
- **Claude Code + Codex + agy + CodeBuddy transcript analysis** - Shared query/analysis surface over all four host schemas
- **3 Prompt Library commands/skills** - Prompt management (`prompt-find`, `prompt-list`, `prompt-show`)
- **Advanced analytics** - jq-based filtering, aggregation, time series; `since`/`until` time filtering on all query and signal paths + `get_timeline`
- **Error analysis** - Aggregate tool errors by name and type, with `data_source` provenance field
- **Quality scanning** - Error/retry/diversity/completion dimensions
- **Work pattern detection** - Tool frequency, hourly activity, context switches
- **Timeline visualization** - Chronological session events as JSON
- **Bug detection** - Error-fix pairs and recurring patterns
- **Tech debt tracking** - TODO/FIXME markers and unresolved errors
- **Edit sequence analysis** - File edit/read patterns, docRole classification, co-accessed document detection
- **File operation tracking** - Identify hotspots and churn
- **No external runtime dependencies** - Single binary MCP server
- **Prompt Learning System** - Save, search, and reuse optimized prompts with project-specific intelligence

---

## Development

### Prerequisites

- Go 1.24 or later (matches the `go` directive in `go.mod`)
- make

### Build from Source

```bash
git clone https://github.com/yaleh/meta-cc.git
cd meta-cc
make build
```

### Development Workflow (3-Tier)

Use the optimized 3-tier workflow for efficient development:

```bash
make dev           # Quick dev build (format + build, <10s)
make commit        # Pre-commit validation (workspace + tests, <60s)
make push          # Full check before push (all checks + lint, <120s)
```

**Workflow**:
1. **Iterate**: Use `make dev` for fast feedback during development
2. **Commit**: Run `make commit` to validate before committing
3. **Push**: Run `make push` for full verification before pushing to remote

### Run Tests

```bash
make test           # Unit tests (fast)
make test-e2e-codex # Codex install/session E2E
make test-all       # Including MCP and Codex E2E tests (~30s)
bash tests/integration/agy-e2e.sh --cwd /path/to/project  # agy install/session/tool-call E2E (live agy required)
make test-coverage  # With coverage report
```

**Coverage Requirement**: Maintain ≥80% test coverage for all code changes.

---

## Platform Support

- Linux (amd64, arm64)
- macOS (Intel, Apple Silicon)
- Windows (amd64)

The agy integration was measured end-to-end on Linux with **agy 1.5.28**. The
installer and the agy provider fail closed rather than guessing if a future agy
release changes its MCP configuration or session-store version.

---

## Contributing

We welcome contributions! Please see:

- **[Contributing Guide](CONTRIBUTING.md)** - Development process and guidelines
- **[Code of Conduct](CODE_OF_CONDUCT.md)** - Community standards

---

## License

MIT License - See [LICENSE](LICENSE) file for details.
