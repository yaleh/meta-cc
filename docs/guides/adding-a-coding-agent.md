# Adding a Coding Agent Provider

This guide records the process for teaching meta-cc a new coding agent, using
the Google Antigravity (`agy`) provider as the worked example. It is written
for maintainers who need to add a fourth (or later) session provider without
re-discovering the integration surfaces.

The short version: a provider is not just a parser. It is a **provider identity
+ locator + parser + host default + raw-file selector + MCP dispatch + analysis
loader + FTS source metadata + packaging + release consistency + docs and
fixtures**. Missing any one of them produces a provider that compiles but is
silently invisible, misclassified, or under-populated through one query surface.

## 1. Confirm the data contract first

Do not guess a store layout or transcript schema. Produce evidence for:

- the session-store root and any environment override;
- the metadata database/schema version and the per-conversation version;
- the transcript file location and record shapes (user, assistant, tool call,
  tool result, error, truncated/full variants);
- how the agent registers an MCP server and passes `META_CC_HOST`;
- what is still unknown, recorded as unknown rather than fabricated.

`agy` case: `gap-agy-mcp-and-session-contract` (status `done`) verified
`agy 1.5.28`, `search_schema_version=3`,
`PRAGMA user_version=1`, the
`conversation_summaries.db` / `conversations/<id>.db` /
`brain/<id>/.system_generated/logs/transcript.jsonl` layout, and the
`META_CC_HOST=agy` registration path. The evidence and remaining unknowns live
in [the agy History Model](../reference/agy-history-model.md) and
[the Integration Guide](integration.md).

## 2. Add the provider identity

- `internal/conversation/provider.go` — add the `ProviderID` constant.
- `internal/provider/interface.go` — the provider contract is four methods:
  `ID`, `IsAvailable`, `ListSessions`, `GetSession`, `LoadTurns` (the last
  three return the canonical `conversation` types).

## 3. Implement the locator

- `internal/locator/<agent>/` — resolve only contract-confirmed paths.
- Validate session IDs lexically before joining them onto a path; reject path
  separators, `..`, and absolute paths.
- Support an explicit store-root override (for `agy`: `META_CC_AGY_ROOT`,
  default `$HOME/.gemini/antigravity-cli`).
- Expose summaries DB, per-conversation DB, compact transcript, and full
  transcript paths.

## 4. Implement the provider

`internal/provider/<agent>/provider.go`:

- Fail closed on an unsupported store version (`ErrUnsupportedVersion`) and on
  malformed transcript records; report line numbers.
- Convert records into `conversation.Turn` / `conversation.Item`; pair tool
  calls with their results by call ID; preserve unknown record types as
  `ItemKindUnknown` instead of dropping them.
- Prefer metadata-only listing (summaries DB) and fall back to on-disk
  conversation/transcript files when a summaries row is missing.
- Record per-row skips through the shared `provider.WarningRecorder` so
  callers can surface "what was quietly excluded".
- Apply the project boundary (see step 12).

## 5. Register selection and host defaults

- `internal/provider/selection/selection.go` — the `providers` slice is the
  single source of truth; `all` and the canonical invalid-provider error are
  derived from it.
- `internal/config/provider.go` — add the `META_CC_HOST` value and make
  `OmittedProviderDefault` resolve to the launching agent.

## 6. Wire the registry and raw-file selection

- `internal/provider/registry.go` — the registry is generic; ensure the new
  provider is constructed and passed in.
- `internal/provider/rawfiles/rawfiles.go` — add `Select<Agent>Files` and make
  `ParseProviderFilter` accept the new name (it delegates to `selection`).

## 7. Wire every MCP surface

- `internal/mcp/executor/querysessions/sessions.go` — add the provider case
  (session listing, exact `session_id` lookup, scope reduction, warnings).
- `internal/mcp/query/discovery/` and `.../metadata/` — add the provider to
  the advertised provider list and per-provider breakdown.
- `internal/analysis/loader.go` — non-Claude providers route through
  `loadProviderData`; verify the new provider is reachable and its warnings
  are threaded through.
- `internal/mcp/tools/tools.go` and `tooldefs_files.go` — **update the
  `provider` parameter descriptions**. This is the single easiest surface to
  forget: the `agy` release shipped 14 tools whose descriptions still said
  `"claude", "codex", or "all"` (tracked as
  `gap-mcp-provider-description-omits-agy`). Derive the text from
  `selection.Names()` and test it.

## 8. Populate token and model metadata

Do not stop at message text. `agy`'s real `PLANNER_RESPONSE` carries
`model`, `input_tokens`, `cache_read_tokens`, and `output_tokens`, but the
first implementation's `transcriptRecord` dropped them, so
`Turn.TokenUsage` / `Session.Model` stayed zero and
`query_session_signals {type:"tokens", provider:"agy"}` returned nothing
(`gap-agy-token-usage-and-model-never-parsed`).

- Parse usage into `Turn.TokenUsage` and aggregate it at session level.
- Set `Session.Model` from the first non-empty model record.
- Make the `type="tokens"` signal projection provider-aware; the current jq
  filter is Claude-record-shaped (`type == "assistant"`, `message.usage`) and
  can never match an agy record.

## 9. Populate session metadata, not just four columns

`agy`'s summaries database already stores `status`, `source`, `agent_name`,
`parent_conversation_id`, `nesting_depth`, `step_count`, and
`last_user_input_time`, but the first implementation selected only
`conversation_id`, `title`, `workspace_uris`, and `last_modified_time`, and
set `CreatedAt = UpdatedAt` from the same value
(`gap-agy-summaries-metadata-columns-unread`).

- Map status/archived, source kind, parent/lineage/nesting, and subagent
  fields with explicit zero-value semantics.
- Use the best available creation timestamp; do not equate created and updated.
- Keep unknown enum values unknown; never silently coerce them to active.

## 10. Make status/archived filters honest

`query_sessions {provider:"agy", status:"active"}` currently errors with a
message claiming only Codex/all support and that "Claude sessions don't carry
this metadata" — which misclassifies agy, whose summaries `status` column is
populated (`gap-agy-status-filter-misclassifies-provider`). Either implement
the filter for the new provider or make the capability/error text accurate.

## 11. Add bounded pagination for scale

Codex exposes `ListSessionsPage` / `FetchSessionsBounded` and the query
handler uses them when `limit > 0`; agy always performs a full-corpus
`ListSessionsFiltered` (`gap-agy-session-listing-unbounded`). Implement a
stable keyset/offset page over the summaries metadata and plug it into the
same bounded branch.

## 12. Make the project boundary shared and explicit

`agy` filters sessions with an exact physical-path comparison. On this host,
`workspace_uris LIKE '%meta-cc%'` matches 17 sessions while the exact
`file:///data/home/yale/work/meta-cc` matches 12; the five excluded sessions
live under `meta-cc-worktrees/.../.probe/ws*`. Claude uses the same exact
project-directory rule and Codex filters by cwd, so this is a shared boundary
semantic, not an agy-only bug (`gap-agy-project-boundary-exact-path`). Put the
rule in `internal/locator/path`, use it in every provider, and keep the
default exact-match isolation while offering an explicit worktree-attribution
option.

## 13. Give FTS a real invalidation fingerprint

`internal/ftsindex/source_meta.go` reads `Extensions.path` (Claude) and
`rollout_path` (Codex). The agy session `Extensions` only carried
`app_data_dir` and `source`, so index invalidation degraded to `UpdatedAt`
(`gap-agy-fts-source-meta-degraded`). Record the transcript path in
`Extensions` and use its size/mtime, with `UpdatedAt` as the fallback.

## 14. Package and install for the host

- **Declare the host once in [`plugin-src/hosts.json`](../../plugin-src/hosts.json).**
  Add an entry (plus its name in `hostOrder`) recording the tracked config path
  and scopes, the `META_CC_HOST` marker, whether the host reads project-scoped
  MCP, skills delivery, the official user-install surface, the dev channel, and
  one verify command with its exit semantics. This file is the single host
  deployment declaration: `internal/config/provider_test.go` fails if a field is
  missing, an unknown host is added, or a registration/install/verify path it
  names does not exist, and `internal/provider/selection/selection_test.go`
  fails if the declared set or order drifts from `selection.Names()`. Keep each
  installer's default config path equal to the declared
  `userInstall.pathSuffix`, and update the Installation Guide's “Host
  deployment contract” section.
- Plugin manifests: `.claude-plugin/`, `.codex-plugin/`, and (for agy)
  `.antigravity-plugin/plugin.json` plus `mcp_config.json`. CodeBuddy
  registration ships as `plugin-src/.codebuddy-mcp.json`
  (`mcpServers.meta-cc` with `type: "stdio"` and `META_CC_HOST=codebuddy`); no
  `.codebuddy-plugin/` assets are shipped until the host publishes a contract
  for registering a locally built plugin.
- `plugin-src/scripts/launch-mcp.js` — resolve the version manifest in
  fallback order (`.claude-plugin`, `.antigravity-plugin`, `.codex-plugin`,
  `.codebuddy-plugin`, then a bare `plugin.json`) and download/verify the
  release binary.
- `scripts/install/install-<agent>-mcp.sh` and the uninstaller — atomic,
  idempotent config merge, preserve unrelated entries, support
  user/workspace/plugin scopes where the host does.
- Pin `META_CC_HOST=<agent>` in the host registration.
- Write diagnostics to **stderr**. A strict stdio client (agy) discards a
  server that writes a non-JSON line to stdout; this was fixed in `89de655`.

## 15. Tests, fixtures, docs, release consistency

- Unit tests for locator and provider: listing, boundary, version rejection,
  malformed/permission/path-escape, tool-call pairing, truncated transcript,
  unknown record shapes.
- MCP integration tests: explicit provider, omitted provider default, `all`
  union, damaged/unsupported session diagnostics.
- Authorized, redacted fixtures plus an e2e script that uses an isolated
  `$HOME` and asserts `initialize` / `tools/list` / read-only `tools/call`.
- Docs: `README.md`, [Installation Guide](installation.md),
  [Integration Guide](integration.md), and a
  `docs/reference/<agent>-history-model.md`.
- Release consistency: add the new manifest to
  `internal/release/consistency_test.go` and
  `scripts/release/pre-release-check.sh`, and make
  `scripts/release/bump-plugin-version.sh` update **every** version surface.
  The agy manifest was missing from the bump script until v3.10.0
  (`3d60f98`), which made the release gate unpassable.

## 16. Verify

```bash
go test ./internal/provider/<agent>/... ./internal/locator/... \
        ./internal/config/... ./internal/provider/selection/... \
        ./internal/mcp/... ./cmd/mcp-server/... ./internal/release/...
go vet ./...
make check-docs
bash tests/scripts/install-<agent>-mcp.test.sh
bash tests/integration/<agent>-e2e.sh --cwd /path/to/project
```

## Worked example: agy

The agy support landed as a dependency chain of five completed tasks:

| Task | Status | Key commit |
|---|---|---|
| `gap-agy-mcp-and-session-contract` | done | `a9bc447` (flip `55250cc`) |
| `gap-agy-provider-locator-parser` | done | `187d00e` |
| `gap-agy-native-mcp-installation` | done | `59bba39`, `4009f64`, `89de655` |
| `gap-agy-provider-fixtures-and-tests` | done | `7c833e8` |
| `gap-agy-end-to-end-support` | done | `1bdb9af` |

`GOAL-001` is still `active` and `AC-001` still `draft`: the goal-level
acceptance script `scripts/agy-support-acceptance.sh` was never committed
(`gap-agy-support-acceptance-script`). Five completed tasks do not by
themselves satisfy a goal-level acceptance criterion.

## Current follow-up gaps

The eight tasks below record the provider-parity work that remains. Status and
dependency edges were read back from the task store; each `task_write` landed
its own commit.

| Task | Status | Depends on | Commit |
|---|---|---|---|
| `gap-agy-support-acceptance-script` | ready | — | `4e73a94` |
| `gap-agy-token-usage-and-model-never-parsed` | ready | — | `ecf2ef8` |
| `gap-agy-summaries-metadata-columns-unread` | todo | token-usage | `c713511` |
| `gap-agy-status-filter-misclassifies-provider` | todo | summaries-metadata | `ab722e6` |
| `gap-mcp-provider-description-omits-agy` | ready | — | `d2f65ad` |
| `gap-agy-session-listing-unbounded` | todo | summaries-metadata | `e986dc3` |
| `gap-agy-fts-source-meta-degraded` | todo | summaries-metadata | `e1923aa` |
| `gap-agy-project-boundary-exact-path` | todo | summaries-metadata, listing, FTS | `e7e0d7e` |

Note: `task_get` does not project `depends_on`; the edges above were verified
from each task's frontmatter.

## Pitfall checklist

- [ ] The provider is reachable from **every** `provider`-accepting tool.
- [ ] Tool schema descriptions list the new provider (derive from `selection`).
- [ ] Token usage and model are parsed and exposed, not dropped.
- [ ] Status/parent/nesting metadata is mapped, and created ≠ updated.
- [ ] `status`/`archived` filters either work or fail with accurate text.
- [ ] Listing is bounded/paginated for large stores.
- [ ] FTS invalidation has a real file fingerprint.
- [ ] The project boundary rule is shared across providers.
- [ ] Diagnostics go to stderr for strict stdio clients.
- [ ] Every version surface is updated by the bump script; release gate passes.
- [ ] Fixtures are authorized/redacted, and an isolated e2e script proves the
      host really spawns the MCP server with `META_CC_HOST=<agent>`.
