# Development channel: run a HEAD build on any supported host

meta-cc ships one switch for all four hosts:
`scripts/install/meta-cc-mcp-sync.sh`. It answers the only question a developer
has when a published build and the checkout disagree: **which build is this
host running, and how do I change that and change it back?**

| Verb | Meaning |
|------|---------|
| `--dev` | point the host at a build of **this checkout's HEAD** |
| `--release` | point the host back at the **stable user-scope install** |
| `--status` | print the channel actually configured: `dev`, `release`, `ambiguous`, `none`, or `not-evaluated` |
| `--install-only` | install the stable binary + launcher at the version-independent path |
| `--verify-install` | falsify the stable install (missing, empty, tampered, unreadable) |

The per-host `devChannel` declaration in
[`plugin-src/hosts.json`](../../plugin-src/hosts.json) is the machine-readable
form of the same contract. This guide is the procedure; that file is the
declaration.

## Authorization: these verbs write user-level configuration

`--dev` and `--release` write the host's **user-level** registration file
(`$HOME/.codebuddy/.mcp.json`, `$HOME/.gemini/config/mcp_config.json`,
`$HOME/.claude/settings.json`, `$HOME/.codex/config.toml`, or this checkout's
own `.claude/settings.local.json` / `.codex/config.toml`). Run them **only when
the user has explicitly authorized changes to those files**. Preview first:

```bash
./scripts/install/meta-cc-mcp-sync.sh --host <host> --dev --dry-run
```

`--dry-run` prints every command it would run (prefixed with `+ `) and writes
nothing to any user configuration. Without `--dry-run` the command applies the
change. Dry-run still validates preconditions, so a `--release` dry run exits
`4` when the stable launcher is missing.

## Prerequisites

- A git checkout of meta-cc and a Go toolchain — `--dev` runs `make stage` and
  points the host at `plugin-src/bin/meta-cc-mcp` (gitignored).
- `node` >= 18 for the MCP launcher and install scripts.
- For `--release`: a stable install at `$HOME/.local/share/meta-cc` (override
  with `--release-root` or `META_CC_SYNC_RELEASE_ROOT`). Create it with
  `--install-only`; the release row points at that root's
  `scripts/launch-mcp.js`.

## Per-host commands

Run from the repository root. `--status` never writes anything.

| Host | Dev | Release | Files written |
|------|-----|---------|---------------|
| Claude Code | `./scripts/install/meta-cc-mcp-sync.sh --host claude --dev` | `./scripts/install/meta-cc-mcp-sync.sh --host claude --release` | `.claude/settings.local.json`, `$HOME/.claude/plugins/known_marketplaces.json` |
| Codex | `./scripts/install/meta-cc-mcp-sync.sh --host codex --dev` | `./scripts/install/meta-cc-mcp-sync.sh --host codex --release` | `.codex/config.toml` (project), `$HOME/.codex/config.toml` |
| agy | `./scripts/install/meta-cc-mcp-sync.sh --host agy --dev` | `./scripts/install/meta-cc-mcp-sync.sh --host agy --release` | `<workspace>/.agents/mcp_config.json`, `$HOME/.gemini/config/mcp_config.json` |
| CodeBuddy | `./scripts/install/meta-cc-mcp-sync.sh --host codebuddy --dev` | `./scripts/install/meta-cc-mcp-sync.sh --host codebuddy --release` | `$HOME/.codebuddy/.mcp.json` |

`--host all --status` reads all four at once. `--json` makes every reading
machine-readable.

### What each channel changes

- **Claude Code.** Dev registers `plugin-src/` as the `meta-cc-dev` directory
  marketplace and enables `meta-cc@meta-cc-dev` in this checkout only. Release
  runs `make uninstall-local` then `make install-user`.
- **Codex.** Dev writes the marked block in the project's `.codex/config.toml`
  with a checkout-relative command (`./plugin-src/bin/meta-cc-mcp`, `cwd="."`),
  so no machine path enters a committed file. Release runs
  `make install-user-codex` and removes that block.
- **agy.** Dev writes exactly one enabled row in the workspace's
  `.agents/mcp_config.json`, pins `META_CC_MCP_BINARY` at the HEAD build, and
  removes the user-scope row first. Release does the reverse: user-scope row →
  stable launcher, workspace row removed.
- **CodeBuddy.** CodeBuddy has one surface, so both channels write the **same**
  managed row: dev adds `META_CC_MCP_BINARY=<HEAD build>` and the checkout
  launcher; release removes the marker and points the row at the stable
  launcher. Exactly one enabled `meta-cc` row exists at every instant.

Both agy and CodeBuddy go through a verbatim JSON merge: unrelated servers,
unknown top-level keys, extra row fields, and `disabledMcpServers` survive
byte-for-byte.

## Procedure: CodeBuddy end to end

```bash
# 1. Preview. Writes nothing; shows the planned build + row rewrite.
./scripts/install/meta-cc-mcp-sync.sh --host codebuddy --dev --dry-run

# 2. Apply the dev channel (only with the user's explicit authorization).
./scripts/install/meta-cc-mcp-sync.sh --host codebuddy --dev
./scripts/install/meta-cc-mcp-sync.sh --host codebuddy --status   # -> codebuddy dev

# 3. Start a NEW CodeBuddy session. Registrations are read at session start,
#    so an already-running session keeps the old tool list.

# 4. Return to the official channel.
./scripts/install/meta-cc-mcp-sync.sh --install-only
./scripts/install/meta-cc-mcp-sync.sh --host codebuddy --release
./scripts/install/meta-cc-mcp-sync.sh --host codebuddy --status   # -> codebuddy release
```

Step 4's `--install-only` sources the binary from `plugin-src/bin/meta-cc-mcp`
(run `make stage` first) and installs the launcher the release row names.
**Rerun `--install-only` after any `make install-user`**: that target rsyncs
with `--delete` and can remove the stable binary and launcher.

The same five steps apply to agy (`--host agy`) and, with their own scopes, to
Claude Code and Codex.

## Verify

`--status` is the first reading. A channel switch is only proven by a **new**
host session that discovers and calls the tools.

```bash
# Configured channel, per host (exit 2 if a host is not-evaluated)
./scripts/install/meta-cc-mcp-sync.sh --host all --status

# Isolated arms: throwaway HOME/config trees, never the real user config
bash tests/scripts/meta-cc-mcp-sync.test.sh
bash scripts/install/test-codebuddy-mcp.sh
META_CC_MCP_BINARY=/abs/path/to/meta-cc-mcp ./scripts/install/test-codebuddy-mcp.sh --live
bash scripts/install/test-agy-mcp.sh

# CodeBuddy full acceptance (offline fixture, then a real host + real session)
bash scripts/codebuddy-support-acceptance.sh
META_CC_CODEBUDDY_LIVE_TEST=1 bash scripts/codebuddy-support-acceptance.sh --cwd /path/to/project
```

A live CodeBuddy check against the row the switch just wrote:

```bash
codebuddy --strict-mcp-config --mcp-config "$HOME/.codebuddy/.mcp.json" \
  -p 'Call mcp__meta-cc__query_sessions with {"provider":"codebuddy","limit":5} and report the count.' \
  --output-format json --model hy4flash-free --permission-mode bypassPermissions \
  --disallowedTools "Bash,Read,Write,Edit,MultiEdit,Glob,Grep,WebFetch,WebSearch,Task,NotebookEdit,TodoWrite,KillShell,BashOutput"
```

The session must show `mcp__meta-cc__query_sessions` in `tools/list` and return
at least one real session. An omitted `provider` resolving to CodeBuddy history
is the proof that the row's `META_CC_HOST=codebuddy` reached the server.

## Roll back

Always roll back with `--release`, not by hand-editing the registration file:

```bash
./scripts/install/meta-cc-mcp-sync.sh --host <host> --release
./scripts/install/meta-cc-mcp-sync.sh --host <host> --status
```

A dev row points **into the checkout**. Deleting or moving the checkout leaves
a dead row; run `--release` before removing a worktree.

## Isolated verification (no user configuration)

Every script accepts a substitute config path, which is how the test suite
proves the merge without touching a real host:

| Host | Override |
|------|----------|
| CodeBuddy | `META_CC_CODEBUDDY_CONFIG=/tmp/cb.json` or the installer's `--config PATH` |
| agy | `META_CC_AGY_CONFIG=/tmp/agy.json` |
| stable root | `META_CC_SYNC_RELEASE_ROOT=/tmp/release` |
| checkout | `--root DIR` |

For a fully isolated run, also set `HOME` to a throwaway directory; that is what
`tests/scripts/meta-cc-mcp-sync.test.sh` does.

## Exit codes

| Code | Meaning |
|------|---------|
| `0` | applied or no-op; `--status` read succeeded |
| `1` | usage / missing required argument |
| `2` | `--status` hit `not-evaluated`, or `--verify-install` failed |
| `3` | a same-named entry the script does not manage was refused (use `--force`) |
| `4` | install source missing (dev binary, checkout launcher, or stable launcher) |
| `5` | copy / hash / read-back failed |

## Troubleshooting

- **`--status` says `ambiguous`.** Two enabled meta-cc rows exist (for agy,
  user-scope and workspace-scope). `--release` collapses them to one.
- **`--status` says `not-evaluated`.** A configuration file exists but is
  unreadable or malformed; the switch refuses to guess. Fix or point the
  override at a valid file.
- **`--release` exits `4`.** The stable launcher is missing. Run
  `make stage && ./scripts/install/meta-cc-mcp-sync.sh --install-only`.
- **New session still lists no meta-cc tools.** The host reads registrations at
  session start — restart it. For CodeBuddy, confirm the row is enabled and not
  listed in `disabledMcpServers`.
- **The dev row runs an old build.** `make stage` writes
  `plugin-src/bin/meta-cc-mcp`; rerun the switch (or `--no-build` only if you
  know that binary is current).
