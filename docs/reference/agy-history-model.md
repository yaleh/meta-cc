# agy History Model (Google Antigravity CLI)

This reference describes how meta-cc reads Google Antigravity (`agy`) session
history through the canonical `Session` → `Turn` → `Item` model (see
`docs/reference/jsonl-schema.md`). It is the provider-level companion to the
measured MCP/session contract in
[Google Antigravity (agy) Integration Contract](../guides/integration.md#google-antigravity-agy-integration-contract)
and to the installation guide
[Installing meta-cc for Google Antigravity (agy)](../guides/installation.md).

Every path and schema below was verified on **agy 1.5.28** on 2026-12-10. The
provider is evidence-bound: it consumes only contract-confirmed fields and
fails closed on anything else.

## Discovery root

| Priority | Source | Notes |
|---|---|---|
| 1 | `META_CC_AGY_ROOT` | meta-cc-specific override; wins when set |
| 2 | `$HOME/.gemini/antigravity-cli` | agy CLI app-data root |

`GEMINI_HOME` / `XDG_CONFIG_HOME` do **not** redirect this root; they only
affect parts of agy's own configuration. Use `META_CC_AGY_ROOT` when the store
lives elsewhere.

## Store layout

| Surface | Path (relative to the root) | Role |
|---|---|---|
| Session index | `conversation_summaries.db` (SQLite, `search_schema_version = 3`) | Listing metadata: id, title, timestamps, `workspace_uris`, run status, source, lineage and nesting columns |
| Per-conversation store | `conversations/<conversation_id>.db` (SQLite, `PRAGMA user_version = 1`, WAL) | Version identity for the conversation |
| Transcript | `brain/<conversation_id>/.system_generated/logs/transcript.jsonl` | Normalized message/tool steps |
| Full transcript | `brain/<conversation_id>/.system_generated/logs/transcript_full.jsonl` | Untruncated lines for steps with `truncated_fields` |
| MCP tool schemas | `mcp/<serverName>/<toolName>.json` | agy's tool-schema cache (not history) |
| Prompt history | `history.jsonl` | Present, intentionally not used (same policy as Codex) |

Session IDs are accepted only as `[A-Za-z0-9][A-Za-z0-9_-]{0,127}`; path
escapes (`../`, absolute paths) are rejected lexically before any file access.

## Version gates

Two version identities are checked before parsing:

- `conversation_summaries.db` must report `search_schema_version = 3`.
- `conversations/<id>.db` must report `PRAGMA user_version = 1` when present.

A different version returns `ErrUnsupportedVersion` with an actionable message
instead of being parsed on a guess. A transcript-only conversation (no
per-conversation DB) is parsed as-is, which is how fixture-backed sessions work.

## Listing and the project boundary

`ListSessions` merges two sources:

1. Rows in `conversation_summaries.db` (metadata first — no transcript is read).
2. Conversations found on disk under `brain/` and `conversations/` that have no
   summaries row.

A session's project boundary comes from the first `file://` URI in
`workspace_uris`. Listing is project-scoped by exact physical-path comparison
with the provider's working directory (the MCP server's cwd, or an explicit
`working_dir`/`cwd`). A session with **unknown** workspace is kept rather than
guessed at; a session recorded for a different project is excluded.

Listing stays metadata-first: summaries rows are not parsed for turn content.
The only transcript access a listing makes is the bounded head scan that
resolves the reported model (see "Model and token usage"); token totals are
materialized only for an exact `GetSession` lookup.

## Session metadata from the summaries row

The summaries row carries more metadata than the session id/title/timestamp
projection used previously. The documented columns map onto the canonical
`Session` like this:

| `conversation_summaries` column | `Session` field | Mapping |
|---|---|---|
| `conversation_id` | `ID` | Read as-is after the lexical id check |
| `title` | `Title` | Read as-is; empty stays empty |
| `workspace_uris` | `CWD` | First `file://` URI (see "Listing and the project boundary") |
| `last_modified_time` | `UpdatedAt` | Parsed with the accepted timestamp shapes |
| `last_user_input_time` | `CreatedAt` | The session's start; falls back to `last_modified_time` when the column is empty, so a store that never populated it keeps the previous behavior |
| `status` | `Status` | Explicit enum map: `CASCADE_RUN_STATUS_IDLE` → `active`. Any other non-empty value is preserved verbatim (never silently folded into `active`); an empty value stays empty. `Archived` is always `false`: the verified store documents no archive marker |
| `source` | `SourceKind` | Read as-is; empty → zero value |
| `parent_conversation_id` | `ParentThreadID`, `Lineage` | Non-empty → the parent id, `lineage=child`, `is_subagent=true`. Empty on a store that has the column → a confirmed `root` (unless nesting says otherwise). A store without the column keeps `Lineage` at its zero (unspecified) value |
| `nesting_depth` | `IsSubagent` | `> 0` → `true`. With an empty parent id it also makes `Lineage` `unknown` rather than `root` (spawn metadata was not recorded) |
| `agent_name` | — | Observed empty; read into the row but not projected (no canonical field) |
| `step_count`, `preview`, `project_id`, `killed`, … | — | Not mapped: no canonical field or no measured semantics yet |

The projection is intersected with the columns that actually exist
(`PRAGMA table_info(conversation_summaries)`): an older store that predates a
documented column is still listed, and the corresponding field keeps its zero
value rather than failing the whole listing or guessing at the data. All values
are scanned through nullable destinations, so a `NULL` column is also a zero
value.

The measured store declares `last_modified_time` and `last_user_input_time` as
`DATETIME` while storing ISO-8601 text in them (`PRAGMA table_info` reports the
declared type; `typeof(value)` reports `text`). The SQLite driver honours the
declaration and returns such a value as `time.Time` on a raw scan, which the
bounded (cursor) path cannot project and which would reformat the stored text.
Every non-numeric column is therefore selected through `CAST(<col> AS TEXT)`,
so both the projected metadata and the keyset cursor carry the exact stored
bytes (a `time.Time` format would turn the date/time space into `T` and break
the continuation comparison). Numeric columns such as `nesting_depth` keep
their native type.

Because `IsSubagent` is now populated, the shared filter dimensions work on
agy metadata the same way they work for Codex: an agy listing can be narrowed
by `parent_thread_id`, `archived`, `status`, and the new `created_at`/
`updated_at` readings feed `created_since`/`updated_since`. A provider-level
listing built with a zero `SessionFilter` excludes subagents; `query_sessions`
defaults `include_subagents` to `true` (so nested agy conversations appear
unless it is set to `false`). `query_sessions` still fails closed on
`source_kind` and `model_provider` for `provider="agy"` — the source vocabulary
is validated against the Codex enum, and the store documents no model-provider
column — and `ancestors_of` remains Codex-only (it traverses the Codex
provider). Because agy documents no archive marker, `archived=false`/
`status="active"` match every row and `archived=true` matches none. Each
`query_sessions` entry renders the mapped fields as `status`, `created_at`,
`updated_at`, `source_kind`, `parent_thread_id`, `lineage` and `is_subagent`.

## Transcript mapping

Each JSONL line becomes a normalized `Item`:

| agy `type` | Normalized |
|---|---|
| `USER_INPUT` | user message |
| `PLANNER_RESPONSE` | assistant message; `thinking` → thinking content; `tool_calls` → tool-call items (`{name, args}`); `model`/`input_tokens`/`cache_read_tokens`/`output_tokens` → the turn's model and token usage (see below) |
| `GENERIC` | tool result when it answers a `PLANNER_RESPONSE` tool call (linked by tool-call id); otherwise passenger/generic content |
| `SYSTEM_MESSAGE` | system message |
| `ERROR_MESSAGE` | error item |
| anything else | preserved as `ItemKindUnknown` (no guessed semantics) |

Tool arguments that are JSON strings stay quoted (`"\"pwd\""`) in the raw
transcript; the parser decodes the JSON value when it is a quoted string.
`truncated_fields` means "read the same `step_index` from
`transcript_full.jsonl`"; a missing full line is a diagnostic, not silently
empty content. Malformed JSON fails closed with a line-numbered error, as does
a documented field carrying the wrong JSON type (e.g. `"input_tokens":
"15200"`): the diagnostic names the field and line rather than coercing the
value to zero.

Observed line shapes (synthetic, authorized sample):

```json
{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","status":"DONE","created_at":"…","content":"<USER_REQUEST>\n…\n</USER_REQUEST>"}
{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"…","model":"…","input_tokens":0,"cache_read_tokens":0,"output_tokens":0,"tool_calls":[{"name":"call_mcp_tool","args":{"Arguments":"{\"limit\":2}","ServerName":"\"quay\"","ToolName":"\"task_list\""}}]}
{"step_index":2,"source":"MODEL","type":"GENERIC","status":"CANCELED","created_at":"…","content":"…"}
```

## Model and token usage

`PLANNER_RESPONSE` carries the model that produced the step and three token
counters. They project onto the canonical model like this:

| Transcript field | Canonical |
|---|---|
| `model` (first non-empty over the session) | `Session.Model` |
| `input_tokens` | `Turn.TokenUsage.InputTokens` (summed per turn) |
| `output_tokens` | `Turn.TokenUsage.OutputTokens` (summed per turn) |
| `cache_read_tokens` | `Turn.TokenUsage.CacheTokens` (summed per turn) |

A missing field is a zero value — "the source did not report it", never an
error. A turn accumulates every `PLANNER_RESPONSE` that lands in it (a tool-call
step followed by a final answer is one turn with the sum of both).

`Session.Model` is populated by a bounded head scan of the transcript, because
the summaries table has no model column; the scan is capped at 64 lines /
256 KiB so a listing stays metadata-first even for a huge transcript.

The session-level cumulative total (`Session.TokenUsage`) is materialized when
one session is resolved through `GetSession` (e.g. `query_sessions` with
`session_id`, or the exact-session query fast path): it sums the loaded turns'
usage, and `query_sessions` emits it as `input_tokens`/`output_tokens`/
`cache_tokens` for an agy entry. A plain listing does not sum transcripts, so
its session entries carry `model` but no token totals.

These values are what `query_session_signals(type="tokens", provider="agy")`
returns. Non-Claude providers are first projected onto the canonical record
shape, so each assistant record carries
`{type:"assistant", message:{model, usage:{input_tokens, output_tokens,
cache_tokens, …}}}` — the individual `PLANNER_RESPONSE` line never reaches the
query filter. Verified against session `802b30f6-831b-4f2e-be52-637a5453ed65`,
whose planner step reports `model="gpt-6.1-sol"`, `input_tokens=15200`,
`cache_read_tokens=0`, `output_tokens=34`.

## FTS invalidation fingerprint

The FTS index (`internal/ftsindex`) skips a session only when its invalidation
fingerprint — path, size, and mtime of the authoritative backing file — is
unchanged. Claude and Codex record that file path in
`Session.Extensions` (`path` / `rollout_path`), and agy now does the same
(`gap-agy-fts-source-meta-degraded`):

| Session source | `Extensions` | Fingerprint |
|---|---|---|
| Summaries row / files-backend, transcript present | `{"app_data_dir","source","path"}` | `path` = absolute `brain/<id>/.system_generated/logs/transcript.jsonl` |
| Conversation DB only (no transcript yet) | `{"app_data_dir","source","path"}` | `path` = absolute `conversations/<id>.db` |
| No local file on disk | `{"app_data_dir","source"}` (no `path`) | Falls back to `Session.UpdatedAt` |

The provider stats the recorded file when it builds the session, so a summary
row whose transcript/conversation DB has since disappeared simply omits
`path` and degrades to the `UpdatedAt` fingerprint. Editing the transcript
changes its size/mtime, which makes `ftsindex.Refresh` reindex the session
instead of skipping it. Switching between the path-backed and `UpdatedAt`
modes is always treated as "changed", so a session never silently keeps a
stale index.

## Privacy

The provider is a local read-only reader. It does not upload anything; results
go only to the MCP client that called it. Queries are project-scoped by
default. Session content can include prompts, command output, and file
excerpts, so treat results with the same sensitivity as the transcripts and do
not commit them or paste them into third-party services. The acceptance probe
prints structural facts (session id, tool name, status) only.

## Known limitations

- SQLite `steps`/metadata BLOBs are protobuf; field names are undocumented, so
  meta-cc reads the transcript JSONL instead of decoding them.
- Model-driven turns can be blocked by quota (`RESOURCE_EXHAUSTED`). Transport
  discovery and probe-side read-only calls still work; the provider read path
  does not depend on a model turn.
- Plugin-scoped MCP activation, `enabledTools`/`disabledTools` effects, and
  `--add-dir`/`--project` semantics are documented by agy but not all measured
  behaviourally; see the integration contract's unknowns list.
- IDE app data (`~/.gemini/antigravity/…`) is a different root from the CLI
  store described here; only the CLI root is supported.

## Verification

```bash
# offline provider/locator/MCP tests
go test ./internal/provider/agy/... ./internal/locator/... ./cmd/mcp-server/...

# live end-to-end acceptance (real agy + real store)
bash tests/integration/agy-e2e.sh --cwd /path/to/project

# installer/verifier tests
bash tests/scripts/install-agy-mcp.test.sh

# release consistency (manifests, docs claims, plugin config)
go test ./internal/release/...
```
