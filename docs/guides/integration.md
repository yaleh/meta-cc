# Meta-CC Claude Code, Codex, agy, and CodeBuddy Integration Guide

This guide explains which meta-cc integration to use in Claude Code, Codex, Google Antigravity (`agy`), or CodeBuddy.

## Integration Surface

| Integration | Claude Code | Codex | Best for |
|-------------|-------------|-------|----------|
| MCP server | Yes | Yes | Session history queries and analysis |
| Prompt-library commands | `/prompt-find`, `/prompt-list`, `/prompt-show` | Native skills: `prompt-find`, `prompt-list`, `prompt-show` | Reusing saved prompts |
| Plugin metadata | Claude Code marketplace/archive plugin | Codex plugin metadata under `~/.codex/plugins/meta-cc/` | Host-native packaging |

The MCP server is the primary integration. It exposes 18 tools for querying and analyzing Claude Code and Codex session history through a provider-aware layer.

## Data Sources

| Provider | Source | Notes |
|----------|--------|-------|
| `claude` | `~/.claude/projects/<project-hash>/*.jsonl` | Host default under Claude Code and for standalone installs. |
| `codex` | Highest-compatible `state_N.sqlite` under the canonical Codex root (`META_CC_CODEX_ROOT` → `CODEX_HOME` → `~/.codex`) plus rollout JSONL files referenced by `threads.rollout_path`; rollout-only fallback when no compatible database exists | Host default under Codex. `~/.codex/history.jsonl` is intentionally not used. See [Discovery roots](../reference/codex-history-model.md#discovery-roots-and-database-compatibility-dir-069). |
| `agy` | `~/.gemini/antigravity-cli/` (`META_CC_AGY_ROOT` overrides the root): `conversation_summaries.db`, `conversations/<id>.db`, and `brain/<id>/.system_generated/logs/transcript*.jsonl` | Host default under agy when `META_CC_HOST=agy` is injected. See [agy History Model](../reference/agy-history-model.md). |
| `codebuddy` | `~/.codebuddy/projects/<encoded-cwd>/<sessionId>.jsonl` (`META_CC_CODEBUDDY_ROOT` overrides the root) | Host default under CodeBuddy when `META_CC_HOST=codebuddy` is injected. No metadata database: listing and metadata are derived from each transcript. See [CodeBuddy History Model](../reference/codebuddy-history-model.md). |
| `all` | All four providers | Results include a provider tag where applicable. |

An omitted `provider` argument resolves to the host that launched the MCP
server (the packaged manifests inject `META_CC_HOST=claude`/`codex`/`agy`/`codebuddy`;
standalone defaults to `claude` — see the
[MCP guide](mcp.md#default-provider-for-manualstandalone-installs-meta_cc_host)).
Explicit `provider` values always override this default.

Google Antigravity (`agy`) **is a session provider** as well as an MCP client:
`provider: "agy"` is accepted, an omitted provider resolves to `agy` when the
server runs with `META_CC_HOST=agy`, and `provider: "all"` includes agy
alongside Claude and Codex. The provider, locator, and parser are documented in
[agy History Model](../reference/agy-history-model.md); the measured MCP and
session-data contract is in
[Google Antigravity (agy) Integration Contract](#google-antigravity-agy-integration-contract).
Installation is covered by [Installing meta-cc for agy and CodeBuddy](installation.md).

CodeBuddy **is a session provider** as well as an MCP client: `provider:
"codebuddy"` is accepted, an omitted provider resolves to `codebuddy` when the
server runs with `META_CC_HOST=codebuddy`, and `provider: "all"` includes
CodeBuddy alongside Claude, Codex, and agy. Its transcript-only store, tool
pairing, token/model surfaces, and explicit unknowns are documented in
[CodeBuddy History Model](../reference/codebuddy-history-model.md); the
registration and acceptance contract is in
[CodeBuddy Integration Contract](#codebuddy-integration-contract). Installation
is covered by [Installing meta-cc for agy and CodeBuddy](installation.md#installing-for-codebuddy).

Use `working_dir` to query a project path different from the current process working directory.

## Installation Paths

### Claude Code Marketplace

Use this when you only need Claude Code integration:

```bash
/plugin marketplace add yaleh/meta-cc
/plugin install meta-cc
```

Restart Claude Code. The plugin provides the MCP server configuration and prompt-library slash commands.

### Codex Plugin Marketplace (preferred for Codex CLI 0.145+)

```bash
codex plugin marketplace add .   # from an extracted release archive, or a git checkout
codex plugin add meta-cc@meta-cc-marketplace
```

Verify with `codex plugin list --json` (installed+enabled) and `codex mcp list`
(exactly one `meta-cc` entry), then start a **new** Codex session — a
running session cannot hot-load a plugin installed after it started. See
[Installation Guide: Method 1b](../tutorials/installation.md#method-1b-codex-plugin-marketplace-preferred-for-codex-cli-0145) for
upgrade/uninstall/troubleshooting details, and the minimal
`codex mcp add meta-cc -- <path>` fallback for an MCP-only install.

### Archive Install (manual copy, Claude Code, or Codex < 0.145)

Use this for Claude Code, or for Codex when the plugin manager above isn't
available:

```bash
./install.sh
```

The archive installer:

- copies `meta-cc-mcp` to `~/.local/bin/`
- installs Claude Code slash commands under `~/.claude/commands/`
- merges Claude Code MCP configuration into `~/.claude/mcp.json`
- installs Codex skills under `~/.codex/skills/`
- installs Codex plugin metadata under `~/.codex/plugins/meta-cc/`

Install one host only:

```bash
INSTALL_CLAUDE=0 ./install.sh  # Codex files only
INSTALL_CODEX=0 ./install.sh   # Claude Code files only
```

Install prompt-library commands and skills without the MCP binary:

```bash
./install-skills.sh
```

Do not run both the Codex plugin-manager install and this manual Codex
install (or the minimal `codex mcp add` fallback) in the same `CODEX_HOME` —
each registers its own MCP server under the name `meta-cc`, and Codex will
show duplicate active registrations rather than merging them.

## Developing meta-cc itself in Codex

Run `make dev-codex` in this checkout (Go and Python 3.11+ required). This
builds and atomically stages `plugin-src/bin/meta-cc-mcp`, then generates
the ignored `.codex/config.toml` with absolute paths to this checkout.
The project configuration disables `meta-cc@meta-cc-marketplace` here and
registers the development MCP directly with `META_CC_HOST=codex`. Other
projects retain their user-scope installation. User configuration, plugin
caches, and `~/.local/share/meta-cc` are not modified.

The checked-in `.agents/skills/` symlinks expose the three prompt-library
skills directly from `plugin-src/skills/`; there is no copied skill payload.
Keep the existing `CODEX_HOME` so session history and user settings remain
available. Codex must trust this project to load its configuration.

After each source change, run `make dev-codex` again and start a new Codex
session to use the rebuilt MCP process. After moving/cloning the checkout,
run it in the new location to regenerate paths. `make configure-codex-dev`
only updates configuration; `make test-codex-dev` checks setup isolation.
The generator preserves unrelated configuration and refuses to overwrite
existing meta-cc tables outside its marked block.

Verify with `codex mcp list --json` from both the repo root and a subdirectory:
there should be exactly one enabled `meta-cc` entry pointing at this checkout's
`plugin-src/bin/meta-cc-mcp`, with the checkout root as `cwd`. In a new session,
use `/mcp` to verify the connection and `$meta-cc:prompt-list` to check skill
discovery (Codex 0.165 exposes these canonical plugin skills with a `meta-cc:`
namespace).
To return to the user installation, remove the marked development block from
`.codex/config.toml` and remove this checkout's `.agents/skills/prompt-*` links.

See the official [Codex project configuration](https://learn.chatgpt.com/docs/config-file/config-advanced)
and [MCP configuration](https://learn.chatgpt.com/docs/extend/mcp) documentation.

## MCP Usage

Ask naturally in either host:

```text
Which tools do I use most often?
Show my work patterns and peak hours
Find user messages mentioning "migration"
Analyze recent errors
Show token usage for recent assistant turns
```

For Codex-specific checks:

```text
Use provider=codex and show recent tool usage
Use provider=codex and find user messages mentioning "release"
Use provider=codex and show token usage
```

For cross-host analysis:

```text
Use provider=all and compare tool usage across Claude Code and Codex
Use provider=all and analyze recent error patterns
```

Common MCP calls:

```javascript
get_work_patterns({
  provider: "all",
  working_dir: "/path/to/project"
})
```

```javascript
query_session_signals({
  type: "tool_stats",
  provider: "codex",
  tool: "exec_command",
  limit: 20
})
```

```javascript
query_session_content({
  role: "user",
  provider: "claude",
  pattern: "test|refactor",
  limit: 20
})
```

See [MCP Query Tools Reference](mcp-query-tools.md) for the full catalog.

## Prompt Library

The prompt library lives in the current project's `.meta-cc/prompts/library/` directory.

Claude Code slash commands:

```text
/prompt-list
/prompt-list sort=usage
/prompt-find release checklist
/prompt-show phase-execution-001
```

Codex skills:

```text
$prompt-list
$prompt-list sort=usage
$prompt-find release checklist
$prompt-show phase-execution-001
```

The commands and skills parse the same Markdown files and frontmatter fields: `id`, `title`, `category`, `keywords`, `usage_count`, `updated`, and `status`.

## Choosing A Method

| Task | Use |
|------|-----|
| Ask about session history, tools, errors, or token usage | MCP tools |
| Browse saved prompts in Claude Code | `/prompt-list` |
| Browse saved prompts in Codex | `$prompt-list` |
| Search reusable prompts in Claude Code | `/prompt-find <keywords>` |
| Search reusable prompts in Codex | `$prompt-find <keywords>` |
| View a saved prompt in Claude Code | `/prompt-show <id>` |
| View a saved prompt in Codex | `$prompt-show <id>` |
| Validate Codex support in development | `make test-e2e-codex` |

## Verification

### Claude Code

1. Restart Claude Code.
2. Ask: `Which tools do I use most often?`
3. Run: `/prompt-list`

### Codex

1. Restart Codex.
2. Ask: `Use provider=codex and show my work patterns`
3. Run: `$prompt-list`

### Development E2E

```bash
make test-e2e-codex
```

This runs two isolated-`CODEX_HOME` test passes:

1. `tests/e2e/codex-e2e.sh` — installs the Codex files (skills/plugin manifest/archive layout) and calls the MCP server over JSON-RPC with `provider: "codex"`.
2. `tests/e2e/codex-plugin-manager-e2e.sh` — builds a local release bundle and drives the real `codex` CLI's `plugin marketplace add` / `plugin add` (preferred path) and `mcp add` (minimal fallback), asserting plugin enablement, skill discovery, single-registration MCP resolution, and a live query against the installed artifact. Requires Codex CLI 0.145+ on `PATH`; it SKIPs with an explicit reason (not a silent pass) if the installed CLI lacks the needed subcommands.

## Troubleshooting

### MCP Tools Are Not Called

- Confirm the host has loaded the MCP server configuration.
- Ask more directly: `Use the meta-cc MCP server to show recent tool usage`.
- Check the binary is available:

```bash
which meta-cc-mcp
```

### Claude Code Prompt Commands Not Found

```bash
ls ~/.claude/commands/prompt-list.md
ls ~/.claude/commands/prompt-find.md
ls ~/.claude/commands/prompt-show.md
```

Restart Claude Code after installing.

### Codex Skills Not Found

```bash
ls ~/.codex/skills/prompt-list/SKILL.md
ls ~/.codex/skills/prompt-find/SKILL.md
ls ~/.codex/skills/prompt-show/SKILL.md
```

Restart Codex after installing.

### Codex MCP Query Returns No Sessions

Check the Codex thread index (meta-cc picks the highest-compatible
`state_N.sqlite`; `state_5.sqlite` is the current Codex CLI schema):

```bash
sqlite3 ~/.codex/state_5.sqlite \
  "select cwd, rollout_path from threads order by updated_at desc limit 10;"
```

If no compatible database exists, meta-cc lists sessions directly from the
rollout trees (`sessions/` and `archived_sessions/`) — verify those contain
`*.jsonl` files whose `session_meta` records the project `cwd`.

If Codex data is stored outside `~/.codex`, set either override
(`META_CC_CODEX_ROOT` wins when both are set):

```bash
export META_CC_CODEX_ROOT=/path/to/codex-home   # meta-cc-only override
# or
export CODEX_HOME=/path/to/codex-home           # Codex CLI's own override
```

The `cwd` in the `threads` table (or in rollout `session_meta`) must match the project path you query with `working_dir`.

## Project Boundary and Worktree Attribution

All four session providers (`claude`, `codex`, `agy`, `codebuddy`) decide "does this
session belong to the project?" with one shared predicate,
`internal/locator/path.WithinProject`:

- **Default — exact physical path.** Both sides are cleaned, made absolute and
  symlink-resolved (`path.PhysicalPath`), then compared as whole paths. A
  session started in a subdirectory, in a linked git worktree, or in a
  prefix-similar sibling such as `meta-cc-other` / `meta-cc2` is a *different*
  project. This keeps cross-project isolation unchanged.
- **Unknown workspace is kept.** A session with no recorded `cwd` satisfies the
  boundary; absence of evidence is not a mismatch. Same for an empty
  `working_dir` (no boundary requested).
- **Opt-in worktree attribution.** Set
  `META_CC_PROJECT_WORKTREE_ATTRIBUTION=1` (also accepts `true`/`yes`/`on`) to
  attribute sessions whose CWD is anywhere under
  `<parent>/<project>-worktrees/<worktree>/...` to `<parent>/<project>`. This
  matches the layout the quay dispatch driver uses for isolated task
  worktrees.

Per provider under the opt-in:

| provider | how worktree sessions join the listing |
| --- | --- |
| `claude` | `path.ProjectPaths` also enumerates each linked worktree root (a directory under `*-worktrees` with a `.git` entry), so its CWD-keyed transcript corpus is included; `GetSession` resolves ids from the same list. |
| `agy` | the summaries' workspace URI is compared with `WithinProject`, so a worktree CWD (including descendants) passes. |
| `codex` | an exact-CWD SQL pushdown cannot express "descendant of", so `query_sessions` clears the pushdown and applies `WithinProject` after listing; the rollout fallback uses the same predicate. Expect the unbounded listing path under the opt-in. |
| `codebuddy` | the transcript's recorded `cwd` is compared with `WithinProject`; a worktree CWD (including descendants) passes. The project-directory encoding is only used to locate files, never as a string prefix boundary. |

Notes:

- Attribution is deliberately one-way and narrow: only `<parent>/<base>-worktrees/...`
  is adopted. `repo-worktrees-evil`, `repo-other`, and `repo2` remain separate
  projects even when the opt-in is on, because matching is component-wise, not
  a string prefix.
- Symlinked aliases of a project (for example a `/home/...` link to a
  `/data/home/...` checkout) match the physical target with or without the
  opt-in.
- Do not enable the opt-in when a workspace's worktree directory holds trees
  from untrusted origins: it intentionally widens what `query_sessions` lists
  for that project.

## Google Antigravity (agy) Integration Contract

> **Status: MCP contract verified and the session provider is implemented.**
> An MCP client that can connect to meta-cc is *still* not the same thing as
> meta-cc supporting agy session history — both are required, and both are now
> delivered: the provider/locator/parser read the store described below, and
> the installer registers the server through agy's official MCP configuration.
> The goal-level acceptance entry point (AC-001) is
> `bash scripts/agy-support-acceptance.sh`; the live end-to-end arm it runs is
> `bash tests/integration/agy-e2e.sh --cwd <project>` (see
> [Verification](#verification-end-to-end)).

Every reading in this section was made on **agy 1.5.28** (`agy --version`) on
2026-12-10 and is reproducible with the probes in
`internal/provider/agy/fixture_contract_test.go` (the live probe is opt-in) and
the commands under [Reproducing the agy probes](#reproducing-the-agy-probes).
Anything not measured is listed as an **unknown**, never inferred.

### MCP registration and configuration

Official references: <https://antigravity.google/docs/mcp>, the bundled skill
docs under `~/.gemini/antigravity-cli/builtin/skills/agy-customizations/docs/`
(`mcp_servers.md`, `plugins.md`), and `agy mcp --help`.

CLI surface (verified against `agy mcp <sub> --help`):

```bash
agy mcp add [--type stdio|http] [--env KEY=value ...] [--header 'K: V' ...] <name> <command|url> [args...]
agy mcp remove <name>
agy mcp list
agy mcp enable|disable <name>
```

Flags must come **before** `<name>`. `--env` is repeatable. On 1.5.28
`agy mcp add --env META_CC_HOST=agy probe node /path/probe.mjs` writes:

```json
{
  "mcpServers": {
    "probe": {
      "command": "node",
      "args": ["/path/probe.mjs"],
      "env": { "META_CC_HOST": "agy" },
      "disabled": false
    }
  }
}
```

Documented optional per-server keys (official docs; not all measured):
`cwd`, `timeoutSeconds`, `enabledTools`, `disabledTools`,
`tools.<toolName>.eager`, `tools.<toolName>.background`, and for Streamable
HTTP `serverUrl`/`url`, `headers`, `oauth`, `authProviderType`.

Configuration scopes:

| Scope | Location | Session behaviour | Reading |
|-------|----------|-------------------|---------|
| Global / user | `~/.gemini/config/mcp_config.json` | Active for all sessions | Verified: `agy mcp add` writes here from an isolated `HOME`; sessions spawn the row. |
| Workspace | `<workspace>/.agents/mcp_config.json` | Active for sessions started in that workspace | Verified: a server declared only here spawned with its `env`, at the workspace `cwd`. `agy mcp list` does **not** show it. |
| Plugin | `<plugin-root>/mcp_config.json` when the plugin is enabled | Active only with that plugin | Official docs; not measured in this task. Observed plugin root: `~/.gemini/config/plugins/<name>/`. |

The global file is resolved relative to **`$HOME`**
(`$HOME/.gemini/config/mcp_config.json`): overriding `GEMINI_HOME` or
`XDG_CONFIG_HOME` alone did not redirect it; overriding `HOME` did. Use a
throwaway `HOME` for isolated MCP-config probes.

### Startup environment, cwd, and workspace discovery

Measured with a stdio probe server that records `process.cwd()`,
`process.argv`, and a filtered `process.env` at spawn:

- The session working directory is the directory `agy` is launched from;
  `stream-json` event `init.init.cwd` matched the server's `process.cwd()`
  exactly (tested from a nested directory).
- A user-level server with no `cwd` inherits the session working directory.
- An explicit `cwd` in the server entry changes the child's `process.cwd()`
  (verified with `/tmp`). The `PWD` environment variable still carries the
  session directory — do **not** treat `PWD` as the spawned cwd.
- The `env` map is injected into the server process; the parent environment is
  still inherited (`HOME`, `PATH`, …). `META_CC_HOST=agy` was readable from the
  server, which is how the packaged meta-cc host can learn it is running under
  agy once an agy manifest exists.
- Workspace discovery walks up from the launch directory: rules (`AGENTS.md` /
  `GEMINI.md`) are loaded from the cwd up to the repository root (bundled
  `rules.md`), and the conversation metadata recorded the enclosing git root
  and branch for a nested launch directory.
- `--add-dir <dir>` (repeatable) adds directories to the workspace;
  `--project` / `--new-project` select a project; `allowNonWorkspaceAccess`
  controls reads/edits outside workspace folders (official docs; not
  behaviourally measured here).
- Agent-run shell commands additionally receive `ANTIGRAVITY_LS_ADDRESS`,
  `ANTIGRAVITY_CSRF_TOKEN`, `ANTIGRAVITY_CONVERSATION_ID`, and
  `ANTIGRAVITY_PROJECT_ID` (bundled `conversations` skill). These are for
  commands the agent runs, not for MCP server processes; not verified from
  outside a session.

### Protocol handshake and tool discovery

Observed stdio sequence (stdout must carry JSON-RPC only — a strict client drops
the server on the first non-JSON line):

1. `server/discover` with `_meta` client info
   `name: "antigravity-client"`, `version: "v1.0.0"` and client capabilities
   (`elicitation`, `roots.listChanged`).
2. On `-32601 Method not found`, fall back to `initialize` with
   `protocolVersion: "2025-11-25"` and the same client info/capabilities.
3. `notifications/initialized`.
4. `tools/list`.
5. `notifications/roots/list_changed` (observed twice in both runs).

Tool loading is lazy by default (official docs + measured): agy writes each
discovered tool schema to `<app-data-dir>/mcp/<serverName>/<toolName>.json`
(CLI root: `~/.gemini/antigravity-cli/mcp/…`). If the schema cannot be written,
agy falls back to eagerly declaring all enabled tools. `tools.<tool>.eager`
pre-registers one tool; `enabledTools` / `disabledTools` filter before
injection; `timeoutSeconds` defaults to 300 s for connect/list and 180 s per
call. The model calls a lazy tool through the built-in `call_mcp_tool`
(`ServerName`, `ToolName`, `Arguments`) after reading the schema file.

### Verified discrepancies (documentation is not enough)

| Documented claim | Measured on 1.5.28 | Use instead |
|------------------|--------------------|-------------|
| `disabled` “suspends a server without deleting its configuration” | `agy mcp disable` still spawned the server at session start and wrote its tool schema | Never rely on `disabled` to guarantee a server is not running; remove the row or isolate the config. |
| `agy mcp list` lists the configured servers | It lists **user-level** registrations only; workspace-`.agents` servers are omitted even though the session spawns them | Treat `agy mcp list` as the user-level registry view, not as complete discovery. |

### Session data contract

CLI app data root: `~/.gemini/antigravity-cli/`.

| Surface | Path | Status |
|---------|------|--------|
| Session index | `conversation_summaries.db` (SQLite, `search_schema_version = 3`) | Verified schema |
| Per-conversation store | `conversations/<conversation_id>.db` (SQLite, `PRAGMA user_version = 1`, WAL) | Verified schema |
| Transcript | `brain/<conversation_id>/.system_generated/logs/transcript.jsonl` and `transcript_full.jsonl` (+ `chunks/transcript*/`) | Verified path and message-step shape; tool-step shape unknown |
| MCP tool schemas | `mcp/<serverName>/<toolName>.json` | Verified |
| Prompt history | `history.jsonl` | Present; intentionally **not** used (same policy as Codex history) |

`conversation_summaries.db`, table `conversation_summaries` (verified columns):
`conversation_id`, `title`, `preview`, `step_count`, `last_modified_time`,
`workspace_uris`, `status`, `source`, `project_id`, `agent_name`,
`parent_conversation_id`, `nesting_depth`, `battle_id`,
`winning_conversation_id`, `not_fully_idle`, `killed`, `last_user_input_time`,
`last_user_input_step_index`, `app_data_dir`, `raw_summary`, `group_id`.
Observed values: `workspace_uris` is a JSON array of `file://` URIs (the launch
directory was the first entry), `project_id = "default-cli-project"`,
`app_data_dir = "antigravity-cli"`, `status = "CASCADE_RUN_STATUS_IDLE"`.
Companion tables: `conversation_parents`, `conversations_fts*`,
`search_schema_version`.

Per-conversation database (verified tables and columns):

```text
trajectory_meta(trajectory_id TEXT, cascade_id TEXT, trajectory_type INTEGER, source INTEGER)
steps(idx INTEGER, step_type INTEGER, status INTEGER, has_subtrajectory NUMERIC,
      metadata BLOB, error_details BLOB, permissions BLOB, task_details BLOB,
      render_info BLOB, step_payload BLOB, step_format INTEGER)
gen_metadata(idx, data BLOB, size INTEGER)
executor_metadata(idx, data BLOB)
parent_references(idx, data BLOB)
trajectory_metadata_blob(id TEXT, data BLOB)
battle_mode_infos(idx, data BLOB)
```

Observed for one synthetic conversation: `trajectory_meta = (trajectory_id,
cascade_id = conversation_id, trajectory_type = 4, source = 17)`; `steps`
contained `(idx 0, step_type 14, status 3, step_format 0)` and
`(idx 1, step_type 17, status 3, step_format 0)`. Cross-checking the
`stream-json` `step_update` names in the same run maps **14 → `user_input`** and
**17 → `error_message`**. All BLOB payloads are protobuf; their *field names
and encoding are not documented* (only wire shape was observed). Do not decode
them by guessed field numbers — read the transcript JSONL instead.

Transcript JSONL (verified message-step line from an authorized synthetic
session; see `tests/fixtures/agy/transcript-user-input-sample.jsonl`):

```json
{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T14:04:59Z","content":"<USER_REQUEST>\nReply with: ok\n</USER_REQUEST>"}
```

Documented fields (bundled `run-workflow` skill and the bundled swarm consumer
`builtin/plugins/swarm/sidecars/swarm_board/main.mjs`):

- `step_index` — 0-based step index.
- `type` — `USER_INPUT`, `PLANNER_RESPONSE`, `SYSTEM_MESSAGE`, `GENERIC` (tool
  results), `ERROR_MESSAGE` (model errors).
- `status` — e.g. `DONE`, `ERROR`, `RUNNING`, `CLEARED`.
- `content` — message text, or tool output on `GENERIC`.
- `thinking` — planner thinking text.
- `tool_calls` — on `PLANNER_RESPONSE`: `[{name, args}]`; string arguments may
  be JSON-quoted.
- `error` — error text on failed steps.
- `truncated_fields` — when present, read the same line from
  `transcript_full.jsonl`.
- `source` — observed `USER_EXPLICIT` for the user turn.

**Observed line shapes (2026-12-10, existing authorized synthetic probe
conversation, model `gpt-6.1-sol`):**

```json
{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"…","model":"gpt-6.1-sol","input_tokens":15200,"cache_read_tokens":0,"output_tokens":34,"tool_calls":[{"name":"call_mcp_tool","args":{"Arguments":"{\"limit\":2}","ServerName":"\"quay\"","ToolName":"\"task_list\""}}]}
{"step_index":2,"source":"MODEL","type":"GENERIC","status":"CANCELED","created_at":"…","content":"Created At: …\nCompleted At: …\nStep was canceled"}
```

This confirms the documented `tool_calls` shape (string arguments stay
JSON-quoted) and the built-in `call_mcp_tool` model-driven MCP path. It does not
make every field mandatory: a `GENERIC` step still has only
`content/created_at/source/status/step_index/type`. Fixtures must stay synthetic
and must not copy message bodies from a user conversation.

`stream-json` print-mode events (verified):

- `init`: `{event, conversation_id, init: {cwd, tools[], permission_mode}}` —
  `tools` listed 60 built-in names; MCP tool names did not appear there in our
  runs (injection happens outside this array; exact mechanism unknown).
- `step_update`: `{conversation_id, step_index, state, step_type}` with string
  types (`user_input`, `error_message`).
- `result`: `{conversation_id, status, response, error, duration_seconds,
  num_turns, usage {input_tokens, output_tokens, thinking_tokens,
  cache_read_tokens, total_tokens}, finished_reason}`.
- A quota failure (`status: "ERROR"`, `RESOURCE_EXHAUSTED (429)`) still creates
  a conversation, writes its transcript, spawns MCP servers, and runs
  `tools/list`. This is what makes MCP transport probing possible without a
  model turn.

Version identifiers: `agy --version`; summaries DB `search_schema_version`;
per-conversation `PRAGMA user_version`; the `app_data_dir` column; and
`installation_id` under the app data root.

### Unknowns and blocked checks

- **New model-driven turns are quota-blocked (not a format unknown).** Every
  fresh model turn currently returns `RESOURCE_EXHAUSTED (429): Individual quota
  reached`, with a reported reset at **2026-12-13T23:25:37Z**. Discovery
  (`initialize`, `tools/list`, schema files) still runs, and a *probe-side*
  read-only `tools/call` over the same registered server row returns data. The
  model-driven `call_mcp_tool` path itself is verified from an existing
  authorized synthetic conversation (see the observed line shapes above), so the
  remaining limitation is quota/availability, not an unverified protocol path.
- `PLANNER_RESPONSE` / `GENERIC` transcript lines: now sampled from an existing
  authorized synthetic conversation (above); message bodies from user
  conversations are still never copied into fixtures.
- SQLite protobuf field names: unknown/undocumented.
- Plugin-scoped MCP activation: not measured (needs a probe plugin install).
- `enabledTools` / `disabledTools` / eager injection: effects not observable
  without a model turn; schema files are written regardless.
- `--add-dir` / `--project` semantics: official docs only.
- `product.v1.ConversationService/*` HTTP API: documented for agent-run shells
  in the bundled `conversations` skill; not exercised from outside a session.
- IDE app data root (`~/.gemini/antigravity/…`) versus CLI
  (`~/.gemini/antigravity-cli/…`): only the CLI was measured.

### Data sources, authorization, and redaction

- The real session samples used by the agy work are **synthetic conversations
  created by this project's own probes** (`agy -p "Reply with: ok"` and small
  tool-call prompts, content authored here). End-to-end acceptance reads one of
  those synthetic conversations in place; it prints structural facts (session
  id, tool name, status) only, never message bodies. No personal user
  conversation was copied or committed.
- Configuration and storage were inspected structurally: paths, table/column
  names, JSON keys, row indexes, and enum values.
- Committed fixtures redact host-specific absolute paths and keep only
  format-bearing fields; see `tests/fixtures/agy/README.md`.
- Every probe that registers an MCP server in the **real** user configuration
  snapshots `~/.gemini/config/mcp_config.json` and restores it byte-for-byte;
  the `sha256` before and after was verified equal. The end-to-end script uses
  an isolated `$HOME` instead, so the real MCP configuration is never written.

### Data privacy requirements

meta-cc is a local-only reader. It does not upload session data anywhere; the
MCP server reads the agy store on the same machine and returns results only to
the MCP client that called it. Operationally:

- The agy provider is project-scoped: `query_*` and analysis tools default to
  the project boundary (the server's working directory, or an explicit
  `working_dir`/`cwd`), so sessions from other projects are not returned.
- `META_CC_AGY_ROOT` is an explicit override for the store root; point it only
  at a directory you are authorized to read.
- Provider selection is explicit when needed: pass `provider: "agy"` rather
  than relying on a default when the host may be ambiguous.
- Session content can include prompts, command output, and file excerpts. Treat
  query results with the same sensitivity as the underlying transcripts, and
  do not paste them into third-party services or commit them to a repository.

### Verification (end-to-end)

#### Goal-level acceptance (AC-001)

`scripts/agy-support-acceptance.sh` is the single reproducible entry point for
the goal-level acceptance criterion. In a clean checkout it always runs the
offline arm:

- `go test ./internal/provider/agy/... ./internal/locator/... ./internal/release/... ./cmd/mcp-server/...`
  (provider/locator/parser, host-default resolution, release and MCP-server
  consistency);
- a structural release-consistency reading: the shipped agy plugin manifest
  version matches `internal/version/release.json`, and the packaged
  `plugin-src/mcp_config.json` row pins `META_CC_HOST=agy` to the real
  launcher;
- `bash tests/scripts/install-agy-mcp.test.sh` (install, byte-identical repeat,
  upgrade, uninstall, unrelated-config preservation, foreign-entry refusal,
  malformed JSON, workspace and native-plugin scopes).

```bash
bash scripts/agy-support-acceptance.sh        # offline arm, exit 0 on success
```

Setting `META_CC_AGY_LIVE_TEST=1` (or passing `--live`) appends the live arm:
it delegates to `tests/integration/agy-e2e.sh` with an isolated `$HOME`, a real
agy session spawn, `initialize` + `tools/list`, the omitted/explicit/all
provider queries, a real conversation read and an uninstall check.

```bash
META_CC_AGY_LIVE_TEST=1 bash scripts/agy-support-acceptance.sh --cwd /path/to/project
# pin a specific authorized conversation for the tool-call read:
META_CC_AGY_LIVE_TEST=1 bash scripts/agy-support-acceptance.sh --cwd /path/to/project --session <conversation-id>
```

The live arm prints structured assertions (session id, tool name,
`tool_result` status) and never message bodies. Exit codes: `0` pass, `1`
usage, `2` a prerequisite (Go, Node, agy, a login token, or the `--cwd`) is
missing, `5` an assertion failed.

#### `tests/integration/agy-e2e.sh` directly

`tests/integration/agy-e2e.sh` is the live acceptance script. It builds the MCP
server, installs the managed row into an **isolated `$HOME`** (preserving an
unrelated server and an unknown top-level key), starts a real agy session so agy
itself spawns the row with `META_CC_HOST=agy`, asserts the MCP handshake and a
clean JSON-RPC stdout, then drives the same configured row for read-only
queries:

- omitted provider → `agy`
- explicit `provider: "agy"` → agy records
- `provider: "all"` → the union includes agy (plus Claude/Codex when present)
- one real agy conversation with a tool call and its result is read through
  `query_session_content` (tool name/status printed; contents are not)

Finally it uninstalls and verifies only the managed row was removed.

```bash
bash tests/integration/agy-e2e.sh --cwd /path/to/project
# pin a specific authorized conversation for the tool-call read:
bash tests/integration/agy-e2e.sh --cwd /path/to/project --session <conversation-id>
```

A quota-limited model turn is tolerated: agy 1.5.28 still creates the
conversation, spawns the configured MCP servers, and runs `tools/list`, which is
what the transport arm asserts. The read-only queries run over the same
configured row and therefore do not depend on a billable model turn.

Keep it paired with the offline checks; the acceptance script already runs both
arms in one command:

```bash
bash scripts/agy-support-acceptance.sh                       # offline
META_CC_AGY_LIVE_TEST=1 bash scripts/agy-support-acceptance.sh --cwd /path/to/project
```

### Reproducing the agy probes

The live probe is opt-in because it writes (then restores) the user-level MCP
configuration:

```bash
META_CC_AGY_LIVE_PROBE=1 go test ./internal/provider/agy -run TestLiveAgyContract -v
go test ./internal/provider/agy -run 'TestTranscriptSample|TestConversationSchema|TestFixtureProvenance' -v
```

Manual readings:

```bash
agy --version
agy mcp add --env META_CC_HOST=agy probe node /path/to/probe.mjs
agy mcp list
agy --output-format stream-json -p="Reply with: ok"   # init/step_update/result + server spawn
agy mcp remove probe
```

## CodeBuddy Integration Contract

> MCP registration and CodeBuddy session history are separate capabilities, and
> both are implemented: `provider: "codebuddy"` is accepted, an omitted provider
> resolves to `codebuddy` when the host marker is present, and `provider: "all"`
> includes it. The single reproducible acceptance entry point is
> `bash scripts/codebuddy-support-acceptance.sh`; the e2e script it runs is
> `tests/integration/codebuddy-e2e.sh` (see [Installation](installation.md#installing-for-codebuddy)).

Every registration and store fact below was measured on CodeBuddy `2.191.1`
(Linux x64) and is recorded with its evidence in
[CodeBuddy History Model](../reference/codebuddy-history-model.md) and
`tests/fixtures/codebuddy/conversation-schema.json`. Unknowns are listed as
unknown; nothing below is inferred from another host's schema.

### MCP registration

CodeBuddy reads stdio servers from `$HOME/.codebuddy/.mcp.json` under
`mcpServers`. meta-cc installs exactly one managed row through
`scripts/install/install-codebuddy-mcp.sh`:

```json
{
  "mcpServers": {
    "meta-cc": {
      "type": "stdio",
      "command": "node",
      "args": ["<absolute launcher>"],
      "env": { "META_CC_HOST": "codebuddy" }
    }
  }
}
```

The host has no known environment variable that identifies itself, so
`META_CC_HOST=codebuddy` must be pinned in the registration row — without it an
omitted `provider` falls back to the standalone `claude` default. The packaged
template is `plugin-src/.codebuddy-mcp.json`; the launcher is
`plugin-src/scripts/launch-mcp.js`. CodeBuddy plugin packaging
(`~/.codebuddy/plugins/`, `known_marketplaces.json`, `.codebuddy-plugin/`) has
no published contract for locally built plugins, so meta-cc ships no
`.codebuddy-plugin/` manifest and the installer intentionally manages only the
MCP row (there is no `--scope workspace`/`plugin`; use `--config PATH` to target
another file). Launcher and server diagnostics are written to **stderr**; a
strict stdio client discards a server that writes a non-JSON line to stdout.

### Session data and provider behaviour

| Surface | Behaviour |
|---|---|
| Store | `~/.codebuddy/projects/<encoded-cwd>/<sessionId>.jsonl`; `META_CC_CODEBUDDY_ROOT` relocates the root (a meta-cc convention, not a CodeBuddy feature). |
| Metadata | No summaries database. Listing derives id/CWD/title/model/token totals from the transcript; `created_at`/`updated_at` come from the first/last timestamped records. |
| Tool calls | `function_call` and `function_call_result` are paired by `callId`; an unmatched call, orphan result, or name mismatch is preserved and surfaced as a warning rather than dropped. |
| Tokens/model | `providerData.rawUsage` / `message.usage` (and `function_call.message.usage`) are normalized into the shared `message.usage` shape (`prompt_tokens`→`input_tokens`, `completion_tokens`→`output_tokens`, cached→`cache_tokens`, reasoning→`reasoning_output_tokens`), deduped per model step (`providerData.messageId`). `query_session_signals(type="tokens")` therefore works without a CodeBuddy-specific filter. |
| Unknown records | A record type the contract does not model is preserved as `ItemKindUnknown` (capped payload), never dropped. Malformed JSON / non-integer timestamps / non-numeric usage fail closed with the transcript path and line number. |
| Project boundary | Exact physical path (`path.WithinProject`); sibling/worktree directories are separate projects unless `META_CC_PROJECT_WORKTREE_ATTRIBUTION=1` opts in. The encoded project directory is a lookup key only, never a prefix match. |
| Status/archived | No status or archived field was observed in the transcript. The provider reports that capability as unavailable rather than guessing. |
| Pagination/FTS | The scan is bounded by the shared page/cursor API; `Extensions` records the transcript path so FTS invalidation uses its size/mtime with `UpdatedAt` as the fallback. |

### Data privacy requirements

The CodeBuddy provider reads the local store only; meta-cc never uploads session
content. The acceptance script's default arm reads **synthetic fixture bytes**
from an isolated `$HOME` and never opens a real session. The opt-in live arm
reads the real store read-only and prints only session ids, counts, tool names,
and the presence of model/token fields — never message bodies. Queries are
project-scoped by default; treat results with the same sensitivity as the
transcripts themselves.

### Verification

```bash
# Offline arm: isolated $HOME + committed fixture, no login or network.
bash scripts/codebuddy-support-acceptance.sh

# Add the real CodeBuddy host and a real history read.
META_CC_CODEBUDDY_LIVE_TEST=1 bash scripts/codebuddy-support-acceptance.sh --cwd /path/to/project
```

The offline arm proves, through the row CodeBuddy actually loads:
`initialize` + `tools/list` over clean JSON-RPC, omitted provider → `codebuddy`,
explicit `provider: "codebuddy"`, `provider: "all"` including `codebuddy` and
excluding another project, a readable session with a linked tool
call/result pair, token/model metadata, and an uninstall that removes only the
managed row. The live arm additionally runs
`scripts/install/test-codebuddy-mcp.sh --live`, where the real CodeBuddy CLI
spawns the row with `META_CC_HOST=codebuddy` and completes
`initialize` + `tools/list` + `tools/call`, then reads a real session under
`--cwd`. Exit codes: `0` pass, `1` usage, `2` a prerequisite is missing, `5` an
assertion failed.

### Integration checklist (adding-a-coding-agent §1–16)

| Guide section | CodeBuddy state | Evidence |
|---|---|---|
| §1 data contract + fixtures | Contract recorded with explicit unknowns; synthetic fixtures only | `docs/reference/codebuddy-history-model.md`, `tests/fixtures/codebuddy/` |
| §2 provider identity / locator | `ProviderCodebuddy`; root override, lexical ID validation, project-directory encoding | `internal/locator/codebuddy/`, `internal/provider/codebuddy/` |
| §3 parser / fail-closed diagnostics | Line-numbered errors, unknown records preserved, warnings threaded | `internal/provider/codebuddy/provider_test.go` |
| §4 tool-call pairing | `callId` pairing; unmatched/orphan warnings | `provider_test.go` (`TestOrphanResultAndNameMismatchWarn`) |
| §5 MCP integration surface | `query_sessions`, content, signals, discovery, sequences, analysis | `internal/mcp/**/codebuddy_test.go` |
| §6 selection / host default | Canonical provider set + `META_CC_HOST=codebuddy` | `internal/provider/selection/selection.go`, `internal/config/provider.go` |
| §7 tool descriptions | Derived from `selection.Names()`, includes codebuddy | `internal/mcp/tools/tools.go`, `tools_test.go` |
| §8 token/model + metadata | Provider-aware normalization, deduped usage, model/title/cwd | `provider_test.go` (`TestFixtureTurnTokenUsage`, `TestFixtureSessionMetadata`) |
| §9 signals projection | Shared `tokens`/`tool_stats` path | `internal/mcp/executor/querysessions/codebuddy_test.go` |
| §10 status/archived | Capability reported unavailable (no field observed) | `internal/provider/records/codebuddy_scope_test.go` |
| §11 bounded pagination | Shared page/cursor API | `provider_test.go` (`TestListSessionsPagePaginatesDeterministically`) |
| §12 exact project boundary | Shared `path.WithinProject` | `provider_test.go` (`TestProjectBoundaryExactPhysicalPath`) |
| §13 FTS fingerprint | Transcript path in `Extensions`, size/mtime, `UpdatedAt` fallback | `provider_test.go` (`TestListSessionsRecordsTranscriptFingerprint`) |
| §14 packaging / installation | Official MCP row + idempotent install/uninstall, stderr diagnostics | `scripts/install/*codebuddy*`, `plugin-src/.codebuddy-mcp.json` |
| §15 tests/docs/release | Unit + integration + e2e, docs, release consistency and bump coverage | `internal/release/`, `scripts/release/`, this guide |
| §16 verification | One acceptance entry point, offline and live arms | `scripts/codebuddy-support-acceptance.sh` |

## Related Documentation

- [Installation Guide](../tutorials/installation.md)
- [Examples](../tutorials/examples.md)
- [MCP Guide](mcp.md)
- [MCP Query Tools Reference](mcp-query-tools.md)
- [JSONL Schema Reference](../reference/jsonl-schema.md)
