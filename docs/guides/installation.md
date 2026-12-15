# Installing meta-cc for Google Antigravity (agy) and CodeBuddy

This guide installs the meta-cc stdio MCP server into Google Antigravity
(`agy`) and CodeBuddy using **only each host's documented mechanisms**, with the
host marker pinned on the server process so the host can identify itself:
`META_CC_HOST=agy` for Antigravity and `META_CC_HOST=codebuddy` for CodeBuddy.
The first half of this guide covers agy; [Installing for
CodeBuddy](#installing-for-codebuddy) covers the CodeBuddy registration.

## Host deployment contract

The four supported hosts (Claude Code, Codex, agy, CodeBuddy) are declared once
in [`plugin-src/hosts.json`](../../plugin-src/hosts.json). Each entry records the
tracked MCP declaration and its scopes, the `META_CC_HOST` marker, whether the
host reads a project-scoped registration, how the prompt-library skills are
delivered, the official user-install surface and dev channel, and one verify
command with its exit semantics.

The declaration is not prose: `internal/config/provider_test.go` asserts the
host set **and order** equal `config.ValidHosts()`, that unknown hosts or
missing `config`/`projectScoped`/`devChannel`/`verify` fields fail closed, and
that every registration file, install script, verify script and doc it names
exists (including the installer's user-config path suffix).
`internal/provider/selection/selection_test.go` asserts the same set and order
equal `selection.Names()`. Adding a host or changing a deployment shape means
editing that one declaration plus the Go provider sets those tests compare
against — not editing each installer independently.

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

## Stable install, upgrades, and verification

meta-cc has one **version-independent** install path for the MCP binary and one
command each to install and to falsify it:

```bash
./scripts/install/meta-cc-mcp-sync.sh --install-only
./scripts/install/meta-cc-mcp-sync.sh --verify-install
```

- `--install-only` installs the official build at
  `$HOME/.local/share/meta-cc/meta-cc-mcp` (override the root with
  `--release-root` or `META_CC_SYNC_RELEASE_ROOT`; a release row written by
  `--host agy|codebuddy --release` pins `META_CC_STABLE_ROOT` to that root, so
  the launcher resolves the same one). It also installs the stable launcher at
  `$HOME/.local/share/meta-cc/scripts/launch-mcp.js`, writes the
  `meta-cc-mcp.version` and `meta-cc-mcp.sha256` sidecars, and then reads all
  of it back: `cmp` against the source build, the digest recomputed, and the
  version printed. The source defaults to
  `<root>/plugin-src/bin/meta-cc-mcp` (run `make stage` first) and can be
  replaced with `--binary PATH`; the version comes from
  `internal/version/release.json`, else the plugin manifest, and can be
  overridden with `--version`.
- `--verify-install` repeats those assertions. It exits **non-zero** for a
  missing, empty, tampered, or version-unreadable copy, or when the installed
  bytes differ from the source build; it exits 0 only for a correct copy.
- The registration rows point at the stable launcher, which never carries a
  version. **Upgrading is `--install-only` again**: the path stays the same and
  only the file content (and the version sidecar) changes, so a host row is
  never rewritten.
- The launcher prefers the stable install over its versioned download cache
  (`plugin-data/mcp-bin/v<version>/<platform>/`). A stale cache can therefore
  not be used silently: `--verify-install` reports drift, and the launcher
  fails closed on a tampered stable copy instead of falling back to the cache.
- **Rerun `--install-only` after any plugin upgrade.** `make install-user`
  rsyncs the plugin tree into the same root and can remove the stable files;
  `--verify-install` then reports `installed binary is missing`.
- The dev channel is unchanged: `--host <h> --dev` sets
  `META_CC_MCP_BINARY=/abs/path/to/<HEAD build>` on that host's row, which
  wins over the stable install. A dev row on one host and a release row on
  another coexist without conflict — `--status` reads each host's own row.

## Dev channel (run this checkout's HEAD)

To run a build from a local checkout instead of the published one, use the
one-key channel switch. `--dev` points the host at this checkout's HEAD build;
`--release` points it back at the stable install above; `--status` reads the
channel that is actually configured.

```bash
# preview — prints the plan and writes nothing
./scripts/install/meta-cc-mcp-sync.sh --host codebuddy --dev --dry-run

# apply (only with the user's explicit authorization: this writes user config)
./scripts/install/meta-cc-mcp-sync.sh --host codebuddy --dev
./scripts/install/meta-cc-mcp-sync.sh --host codebuddy --status

# return to the official channel
./scripts/install/meta-cc-mcp-sync.sh --install-only
./scripts/install/meta-cc-mcp-sync.sh --host codebuddy --release
```

The same pattern works for `claude`, `codex`, and `agy`; each host's exact dev
and release command, the files each one writes, the restart requirement, and
the rollback procedure are in
[Development channel: run a HEAD build on any supported host](dev-channel.md).
Restart the host afterwards: MCP registrations are read at session start.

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
unknown top-level keys, are preserved. Upgrade the binary itself separately
with `--install-only` and re-check it with `--verify-install` (see
[Stable install, upgrades, and verification](#stable-install-upgrades-and-verification));
the registration row does not change.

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

## Installing for CodeBuddy

CodeBuddy reads stdio MCP servers from `$HOME/.codebuddy/.mcp.json` under the
`mcpServers` key. meta-cc registers one managed row and pins
`META_CC_HOST=codebuddy` on the server process, which is what makes an omitted
`provider` resolve to CodeBuddy history instead of the standalone `claude`
fallback.

| Scope | What it writes | When it is active |
|-------|----------------|-------------------|
| `user` (default) | `$HOME/.codebuddy/.mcp.json` | Every CodeBuddy session |

CodeBuddy's plugin packaging (`~/.codebuddy/plugins/`,
`known_marketplaces.json`, `.codebuddy-plugin/`) has no published contract for
registering a locally built plugin, so the installer deliberately manages only
the MCP row: there is no `--scope workspace` or `--scope plugin`. Use
`--config PATH` to target another JSON file (tests, isolated homes).

### Install

```bash
./scripts/install/install-codebuddy-mcp.sh
```

The merge is atomic and idempotent. It writes

```json
{"type":"stdio","command":"node","args":["<absolute launcher>"],"env":{"META_CC_HOST":"codebuddy"}}
```

and preserves unrelated servers, unknown top-level keys, extra fields on the
managed row, and the rest of `disabledMcpServers`; `meta-cc` is removed from
`disabledMcpServers` because installing means enabling. A same-named entry this
tool does not manage is refused unless `--force` is given (a timestamped backup
is written first).

### Verify

```bash
./scripts/install/test-codebuddy-mcp.sh
```

The default arms never touch the real user config: they assert the managed row,
idempotent reinstall, uninstall scope, foreign-entry refusal, malformed-JSON
handling, launcher stdout/stderr discipline, and the packaged
`plugin-src/.codebuddy-mcp.json` contract. To drive a real CodeBuddy host over a
throwaway config:

```bash
META_CC_MCP_BINARY=/abs/path/to/meta-cc-mcp ./scripts/install/test-codebuddy-mcp.sh --live
```

The live arm asserts that CodeBuddy spawned the registered server with
`META_CC_HOST=codebuddy`, completed `initialize` + `tools/list` + `tools/call`,
and discovered the real `query_sessions` tool over a clean JSON-RPC stdout.

### Repeat installs, upgrades, and uninstall

Repeating the install is a no-op (byte-identical config). Upgrading the meta-cc
binary is independent of the registration row: `--install-only` replaces the
content at the stable path
(`$HOME/.local/share/meta-cc/meta-cc-mcp`), `--verify-install` re-checks it, and
the row is not rewritten. Uninstall removes only the managed row and its
`disabledMcpServers` entry:

```bash
./scripts/install/uninstall-codebuddy-mcp.sh
```

### End-to-end acceptance

```bash
# offline: isolated $HOME + committed fixture; no login or network needed
bash scripts/codebuddy-support-acceptance.sh

# live: real CodeBuddy host spawns the row and reads a real session
META_CC_CODEBUDDY_LIVE_TEST=1 bash scripts/codebuddy-support-acceptance.sh --cwd /path/to/project
```

The isolated arm seeds a throwaway `$HOME` from
`tests/fixtures/codebuddy/session-basic.jsonl`, installs the managed row at the
default `$HOME/.codebuddy/.mcp.json` path, spawns that row exactly as CodeBuddy
would, and asserts `initialize` / `tools/list` / read-only `tools/call`:
omitted provider resolving to `codebuddy`, explicit `provider: "codebuddy"`,
`all` including `codebuddy` (and excluding another project's session), a
readable session with a linked tool call/result pair, and token/model metadata
through `query_session_signals(type="tokens")`. The live arm additionally proves
the real host spawns the row with `META_CC_HOST=codebuddy` and lists/reads a real
CodeBuddy session under `--cwd`.

### Data privacy

The acceptance script's default arm reads only synthetic fixture bytes from an
isolated `$HOME`; no real CodeBuddy session is opened. The live arm reads the
real CodeBuddy store read-only and prints only session ids, counts, tool names,
and the presence of model/token fields — never message bodies. Queries are
project-scoped by exact physical path, so sibling projects and worktrees are not
returned unless explicitly requested. See
[CodeBuddy History Model](../reference/codebuddy-history-model.md) for the store
layout, boundary rule, and unknowns.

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

CodeBuddy's suites are:

```bash
bash scripts/install/test-codebuddy-mcp.sh         # installer/verifier
bash tests/integration/codebuddy-e2e.sh            # isolated $HOME + fixture
bash scripts/codebuddy-support-acceptance.sh       # AC-002 entry point (offline)
```

Set `META_CC_CODEBUDDY_LIVE_TEST=1` (or pass `--live`) to add the real-host
session to either the e2e script or the acceptance entry point.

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
- `install-codebuddy-mcp: refusing to replace the existing unmanaged "meta-cc" entry`
  — another tool owns that row. Inspect `$HOME/.codebuddy/.mcp.json`, then use
  `--force` to replace it (a timestamped backup is written).
- `invalid META_CC_HOST="codebuddy"` at server start — the launcher resolved an
  older `meta-cc-mcp` release that predates CodeBuddy provider support. Upgrade
  the binary or point `META_CC_MCP_BINARY` at a build from this tree.
- `installed binary is missing: .../meta-cc-mcp` — the stable install is
  absent (a plugin upgrade may have rsynced over it). Run
  `./scripts/install/meta-cc-mcp-sync.sh --install-only`, then
  `--verify-install`.
- `installed binary is tampered: recorded sha256 ... != actual ...` or
  `installed binary differs from source` — the stable copy no longer matches
  what `--install-only` recorded. Rerun `--install-only` from the intended
  build; do not run the mismatch.
- `stable install ... does not match its recorded sha256` at launcher start —
  the launcher refuses to execute a modified stable copy rather than fall
  back to the versioned download cache.
- CodeBuddy lists no sessions — check that the server process has
  `META_CC_HOST=codebuddy` (an omitted provider otherwise resolves to `claude`)
  and that the query boundary is the project whose sessions you expect; the
  exact physical-path boundary does not attribute worktree siblings by default
  (set `META_CC_PROJECT_WORKTREE_ATTRIBUTION=1` to opt in).
