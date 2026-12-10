# Installing meta-cc for Google Antigravity (agy)

This guide installs the meta-cc stdio MCP server into Google Antigravity
(`agy`) using **only agy's documented mechanisms**, with `META_CC_HOST=agy`
pinned on the server process so the host can identify itself.

Three scopes are supported:

| Scope | What it writes | When it is active |
|-------|----------------|-------------------|
| `user` (default) | `$HOME/.gemini/config/mcp_config.json` | Every agy session |
| `workspace` | `<workspace>/.agents/mcp_config.json` | agy sessions started in that workspace |
| `plugin` | a native agy plugin installed with `agy plugin install` | While the plugin is installed |

The same repository also publishes Claude Code and Codex plugin manifests;
those are separate files and are not reused for agy. In particular, agy
plugins have **no slash commands**, so this install ships none. The plugin
scope ships the MCP server and the three portable skills (`prompt-find`,
`prompt-list`, `prompt-show`) that agy's plugin loader supports.

## Status of agy session support

> MCP registration, `META_CC_HOST=agy`, and the agy session provider
> (`provider: "agy"`, the agy host's omitted-provider default, and `all`
> aggregation) are implemented. Use a `meta-cc-mcp` build that includes the agy
> provider: the MCP launcher resolves the release asset matching the plugin
> version, and a **release older than the one that ships agy support rejects
> `META_CC_HOST=agy` at startup** with an actionable error. Installing the
> configuration now is safe — it does not change when the binary is upgraded.

Being able to connect an MCP client and being able to read a host's session
history are separate capabilities; this guide covers the former, and the agy
provider is what supplies the latter.

## Requirements

- `agy` 1.5.28 or later on `PATH` (verified on Linux; see
  [Platforms](#platforms)).
- `node` >= 18 (the MCP launcher and the install scripts use it).
- The meta-cc plugin tree (a git checkout, or an extracted release bundle).

## User-scope install (recommended)

From the repository root:

```bash
./scripts/install/install-agy-mcp.sh
```

This writes exactly one managed entry into
`$HOME/.gemini/config/mcp_config.json`:

```json
{
  "mcpServers": {
    "meta-cc": {
      "command": "node",
      "args": ["/abs/path/to/plugin-src/scripts/launch-mcp.js"],
      "env": { "META_CC_HOST": "agy" }
    }
  }
}
```

`args[0]` is the meta-cc MCP launcher: on first start it resolves the platform,
downloads the matching `meta-cc-mcp` release asset, verifies its SHA-256 against
the release `checksums.txt`, and caches it outside the plugin tree. A release
bundle or a local build can be used offline with
`META_CC_MCP_BINARY=/abs/path/to/meta-cc-mcp`.

Options:

```text
--name NAME          server name (default: meta-cc)
--launcher PATH      launcher to register (default: <repo>/plugin-src/scripts/launch-mcp.js)
--config PATH        explicit config file (overrides the scope's default path)
--force              replace/remove a same-named entry this tool does not manage
--dry-run            show what would change; write nothing
--json               machine-readable result
```

### Verify

```bash
./scripts/install/test-agy-mcp.sh
```

The verifier checks the managed entry, resolves the launcher with a dry run,
and (when `agy` is available) confirms `agy mcp list` shows the server. It never
writes configuration.

For the full official-mechanism check — a real agy session, a server spawned
with `META_CC_HOST=agy`, `initialize` + `tools/list`, and a read-only
`tools/call` — run:

```bash
META_CC_MCP_BINARY=/abs/path/to/meta-cc-mcp ./scripts/install/test-agy-mcp.sh --live
```

`--live` snapshots `$HOME/.gemini/config/mcp_config.json`, registers a throwaway
probe server through the same installer, runs one agy turn, asserts the spawn
environment and handshake, makes a read-only call, then removes the probe and
restores the config byte-for-byte. It requires a logged-in `agy`.

For the full acceptance run — isolated install, real agy spawn, host-default /
explicit-`agy` / `all` queries, and an end-to-end read of a real agy conversation
with tool calls — use:

```bash
bash tests/integration/agy-e2e.sh --cwd /path/to/project
```

The script builds the MCP server from this checkout, uses an isolated `$HOME`
(so your real agy configuration is never written), and uninstalls at the end.
A quota-limited model turn is not a failure: agy still spawns the configured
servers and completes discovery, and the read-only queries run over the same
registered row.

### Repeat installs and upgrades

Re-running the installer is a no-op when nothing changed (the file is left
byte-identical). If the launcher moved — for example after upgrading to a new
release directory — the managed entry is updated in place. Other servers, and
unknown top-level keys, are preserved.

### Uninstall

```bash
./scripts/install/uninstall-agy-mcp.sh
```

Only the managed entry is removed. Other servers and unknown keys stay; the file
is not deleted. agy's own tool-schema cache under
`$HOME/.gemini/antigravity-cli/mcp/<server>/` is a runtime artifact and is left
for agy to regenerate. Repeating the uninstall is a no-op.

## Workspace-scope install

```bash
./scripts/install/install-agy-mcp.sh --scope workspace --workspace /path/to/project
```

Writes `<workspace>/.agents/mcp_config.json`. agy spawns workspace servers for
sessions started in that workspace, but **`agy mcp list` does not show them** —
that command is a user-level registry view. Use
`./scripts/install/test-agy-mcp.sh --scope workspace --workspace /path/to/project`
to verify. The entry contains an absolute launcher path, so do not commit it to
a shared repository; point `--launcher` at a stable installation location if
you intend to share it.

## Plugin-scope install

```bash
./scripts/install/install-agy-mcp.sh --scope plugin
./scripts/install/test-agy-mcp.sh --scope plugin
./scripts/install/uninstall-agy-mcp.sh --scope plugin
```

The installer stages only the agy-supported components and runs
`agy plugin validate --strict` before `agy plugin install`:

```text
.antigravity-plugin/plugin.json   native manifest (name, version, author, URLs)
mcp_config.json                   {"mcpServers": {"meta-cc": {...}}} with META_CC_HOST=agy
scripts/launch-mcp.js             MCP launcher, resolved relative to the plugin root
.claude-plugin/plugin.json        version source for the launcher (same release)
skills/{prompt-find,prompt-list,prompt-show}/SKILL.md
bin/                              copied when present (release bundles include the binary)
```

agy resolves `./scripts/launch-mcp.js` against the plugin directory and runs the
server with that directory as its working directory (measured on agy 1.5.28).
The installed plugin can be inspected with `agy plugin list --json` and
revalidated with `agy plugin validate <installed-path> --strict`.

The plugin scope does **not** ship `commands/` or a Claude `.mcp.json` into the
agy plugin: agy plugins have no commands and read MCP servers from
`mcp_config.json`. `agy plugin validate --strict` passes for the staged tree.

## What is preserved

Every write is an atomic replace of a single JSON file after a successful parse.
Unrelated servers, unknown top-level keys, and other files are untouched. A
same-named entry that does not carry this tool's signature (`command: "node"`
with `env.META_CC_HOST: "agy"`) is treated as foreign and is never replaced or
removed unless `--force` is given; a forced replacement writes a timestamped
`mcp_config.json.meta-cc-backup-<epoch>` beside it. Malformed JSON is refused,
never overwritten.

## Data privacy

meta-cc runs locally. The MCP server reads the agy store
(`~/.gemini/antigravity-cli/`, or `META_CC_AGY_ROOT`) and returns query results
only to the MCP client that called it; it does not upload session data or
contact a meta-cc service. Session content can contain prompts, command output,
and file excerpts, so treat MCP results with the same sensitivity as the
transcripts themselves: do not paste them into third-party services or commit
them to a repository. Queries are project-scoped by default (the server's
working directory or an explicit `working_dir`/`cwd`), so other projects'
sessions are not returned unless you ask for them. See
[agy History Model](../reference/agy-history-model.md) for the exact store
layout and boundary rules.

## Automated tests

```bash
bash tests/scripts/install-agy-mcp.test.sh
```

The suite exercises clean install, verify, repeat install (byte-identical),
upgrade, uninstall, unrelated-config preservation, foreign-entry refusal and
backup, malformed-JSON refusal, workspace scope, dry run, and (when `agy` is on
`PATH`) the native plugin scope with `agy plugin validate --strict` and
`agy plugin list --json`. Set `META_CC_AGY_LIVE_TEST=1` to add the live session
test; it writes and restores the current user's agy MCP config.

## Platforms

Verified on Linux x86-64 with agy 1.5.28. The installers are bash scripts and the
launcher supports `linux/{x64,arm64}`, `darwin/{x64,arm64}`, and `win32/x64`
Node runtimes, but only the Linux path was exercised by this task. Check
`agy --version` and the platform table in
[`plugin-src/scripts/launch-mcp.js`](../../plugin-src/scripts/launch-mcp.js)
before relying on an unverified platform.

## Troubleshooting

- `install-agy-mcp: the agy CLI is not on PATH` — install Antigravity first; the
  plugin scope needs the CLI for `validate`/`install`.
- `refusing to replace the existing unmanaged "meta-cc" entry` — another tool
  owns that entry. Inspect it in `mcp_config.json`, then use `--force` to
  replace it (a backup is written).
- `invalid META_CC_HOST="agy"` at server start — the launcher resolved an older
  `meta-cc-mcp` release that predates agy provider support. Upgrade the binary
  (or point `META_CC_MCP_BINARY` at a build from this tree).
- `agy mcp list` does not show a workspace server — expected; workspace
  registrations are not part of the user-level registry view.
