# CodeBuddy History Model

This reference records how CodeBuddy stores session history and what meta-cc may
safely rely on when implementing a `codebuddy` provider. It is the provider-level
companion to `docs/guides/adding-a-coding-agent.md` and follows the same
evidence-first rule as [the agy History Model](agy-history-model.md): every
path, key, and type below was **observed** on the host, and anything not proven
is listed as **unknown** rather than guessed.

The document is deliberately narrower than the agy contract: CodeBuddy exposes a
plain JSONL transcript and **no metadata database**, so listing, metadata, and
token accounting all have to be derived from the transcript records themselves.

## Evidence basis

| Item | Value |
|---|---|
| Measured on | 2026-12-14 (Linux, `linux/x64`) |
| CodeBuddy host version | `2.191.1` (`~/.codebuddy/sessions/<pid>.json` → `version`) |
| Session files inspected | `~/.codebuddy/projects/**/*.jsonl` (structurally; real content was never copied) |
| Records sampled | 4,420+ records across 300+ sessions for type/field distributions |
| Fixture counterpart | [`tests/fixtures/codebuddy/`](../../tests/fixtures/codebuddy/) |

The inspection was **structural only**: directory names, JSON key sets, value
types, enum values, and pairing relationships. User-authored text, prompts, tool
output, and absolute host paths from real sessions do not appear in this
document or in the committed fixtures. See the fixture README for provenance.

## Discovery root

| Priority | Source | Notes |
|---|---|---|
| 1 | `META_CC_CODEBUDDY_ROOT` | meta-cc-specific override (proposed; mirrors `META_CC_AGY_ROOT`); wins when set |
| 2 | `$HOME/.codebuddy` | CodeBuddy app-data root observed on this host |

CodeBuddy's own environment variables are not known to redirect this root.
`META_CC_CODEBUDDY_ROOT` is therefore the only supported relocation mechanism
for tests and isolated homes. This override is a **meta-cc convention**, not a
CodeBuddy feature, so it must be implemented by the locator.

## Store layout

| Surface | Path (relative to the root) | Role / disposition |
|---|---|---|
| Session transcripts | `projects/<encoded-cwd>/<sessionId>.jsonl` | **Primary history source.** One JSONL file per session. |
| Live session registry | `sessions/<pid>.json` | Running-process heartbeat (`pid`, `sessionId`, `cwd`, `startedAt`, `url`, `version`, …). Not history. Not used for listing. |
| Traces | `traces/<pid>/trace_<id>.jsonl` | Auxiliary agent-workflow traces (`trace_start`, …). Separate format. Not modeled. |
| File history | `file-history/<sessionId>/<blobId>@v<N>` | Per-session file snapshots. Separate format. Not modeled. |
| Local storage | `local_storage/entry_<hash>.info` | UI/app state. Not history. |
| Prompt history | `history.jsonl` | `{display, pastedContents, timestamp, project}` prompt log. Present but intentionally **not** used (same policy as Codex/agy). |
| Logs | `logs/<date>/<project>__<hash>.log` | Diagnostics. Not history. |
| Plugins | `plugins/known_marketplaces.json`, `plugins/install-counts-cache.json` | Marketplace metadata (zip-based). No confirmed plugin manifest precedent yet — see “Host registration”. |
| Config | `.mcp.json`, `settings.json` | MCP server registration and trusted directories. |

> **No metadata database exists.** A recursive search of `~/.codebuddy` (depth 3,
> plus the `projects/` tree) found **no `*.db`, `*.sqlite`, or `*.db-wal` file**
> and no summaries/index database. Unlike agy (summaries DB) and Codex
> (state SQLite), CodeBuddy metadata must be parsed from each session JSONL.
> `ListSessions` is therefore necessarily a scan of `projects/*/*.jsonl`; the
> provider must bound/paginate that scan (see `CODEBUDDY-006`).

### Project directory encoding

The directory name under `projects/` encodes the session's working directory:

1. Take the physical cwd.
2. Replace `/` (and Windows `\`) separators with `-`.
3. Replace `:` (Windows drive letters) with `-`.
4. **Strip the leading `-`.**

Example: `/work/example-project` → `work-example-project`, and `/tmp` → `tmp`.

`internal/locator/path.PathToHash` performs the separator/colon replacement but
**keeps the leading `-`** (Claude Code's spelling is `-work-example-project`).
CodeBuddy's spelling is therefore `strings.TrimPrefix(PathToHash(cwd), "-")`,
not `PathToHash(cwd)` directly. The locator must apply that trim; hashing the
untrimmed value silently misses every session.

One caveat: `PathToHash` also resolves symlinks (`filepath.EvalSymlinks`) before
hashing, while CodeBuddy's directory name is derived from the cwd it recorded.
Apply the separator/colon rule to the recorded cwd (or verify the resolved
spelling still matches) rather than assuming the two calls are byte-identical on
a symlinked path.

Session IDs are UUID-shaped (`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`,
36 chars). As with the other providers, validate the id lexically (reject path
separators, `..`, absolute paths) before joining it onto a path.

## File and record structure

One UTF-8 JSON object per line, newline-delimited, in roughly chronological
order. There is **no file header and no schema/version marker** — see
“Versioning and unknowns”.

Common top-level fields (present per record type, not uniformly):

| Field | Type | Meaning |
|---|---|---|
| `type` | string | Discriminator (see record table) |
| `id` | string (UUID) | Record id; absent on `file-history-snapshot` |
| `parentId` | string (UUID) | Link to the preceding content record's `id` in the common case; absent on some user messages and metadata records |
| `timestamp` | integer | Unix epoch **milliseconds** |
| `sessionId` | string (UUID) | Owning session; absent on some metadata/derived records |
| `cwd` | string | Absolute working directory; present on content records, **not** on `session-meta` |
| `_meta` | object | Tracing metadata: `traceparent`, `baggage` (OpenTelemetry-style). Not history; ignore. |

`parentId` is a mostly-linear chain: in the sampled sessions, 141 of 147
parented records pointed at the immediately preceding record's `id`. Occasional
interleaved metadata records (`session-meta`, `ai-title`, `file-history-snapshot`)
break strict adjacency, so a parser must not assume `parentId == previous line`.
It must also not assume every record is parented (some user messages and all
`file-history-snapshot` records have no `parentId`).

### Record types

Every type below was observed on this host. The fixture exercises the
format-bearing ones.

| `type` | Role | Key fields |
|---|---|---|
| `session-meta` | Session envelope / metadata | `meta` **or** `contextWindow` **or** `storeId`; no `cwd` |
| `message` | User or assistant text | `role`, `content[]`, `providerData`, optional `status` |
| `reasoning` | Assistant reasoning | `content: []`, `rawContent[]`, `providerData.model` |
| `function_call` | Tool invocation | `callId`, `name`, `arguments` (JSON string), `providerData`, optional `message.usage` |
| `function_call_result` | Tool result | `callId`, `name`, `status`, `output`, `providerData.toolResult` |
| `summary` | Initial-user-message summary | `summary`, `providerData.source` |
| `ai-title` | Generated session title | `aiTitle`, `sessionId`, `cwd` |
| `context-usage` | Context-window accounting | `contextTokens`, `usageByCategory`; no `sessionId` |
| `file-history-snapshot` | File snapshot marker | `messageId`, `isSnapshotUpdate`, `snapshot`; no `id`/`sessionId` |
| `model-usage` | Standalone per-call usage | `providerData.rawUsage`, `providerData.usage`, `providerData.model` |
| `turn-metrics` | Per-turn timing | `durationMs`, `tokenDelta`; no `sessionId` |

#### `session-meta`

Three observed variants:

```jsonc
// variant A — plain metadata envelope (most common)
{"type":"session-meta","id":"<uuid>","sessionId":"<uuid>","timestamp":<ms>,
 "meta":{"codebuddy.ai/hostKind":"unopted"}}

// variant B — context-window pointer
{"type":"session-meta","id":"<uuid>","sessionId":"<uuid>","timestamp":<ms>,
 "contextWindow":{"id":"<uuid>","messageId":"<32hex>","previousId":"<32hex>? "}}

// variant C — store identity
{"type":"session-meta","id":"<uuid>","sessionId":"<uuid>","storeId":"agent-<uuid>",
 "timestamp":<ms>,"contextWindow":{...}}
```

`meta` keys observed across sessions:

| Key | Observed value(s) | Meaning |
|---|---|---|
| `codebuddy.ai/hostKind` | `"unopted"` | Host mode; only value seen |
| `codebuddy.ai/sessionTitle` | array of `{type,id,timestamp,aiTitle}` | Embedded title events |
| `codebuddy.ai/mainAgent` | `"general-purpose"` (one session) | Agent identity; rare |
| `codebuddy.ai/toolMode` | `"cli"` (one session) | Tool mode; rare |
| `activeGoal` | `null` (one session) | Goal linkage; never non-null here |
| `forkedFrom` | string (one session) | Fork lineage hint; rare |

`session-meta` never carries `cwd`. Do not read the session's project path from
it; take `cwd` from content records (`message`, `function_call`, …).

#### `message`

**User message** (no `status`):

```jsonc
{"id":"<uuid>","timestamp":<ms>,"type":"message","role":"user",
 "content":[{"type":"input_text","text":"..."}],
 "providerData":{"startsNewUserRequest":true,"agent":"cli","conversationRequestId":"<32hex>"},
 "__codebuddyLocal":{"sensitiveUserInputReviewed":true},
 "sessionId":"<uuid>","cwd":"/abs/path","_meta":{...}}
```

**Assistant message**:

```jsonc
{"id":"<uuid>","parentId":"<uuid>","timestamp":<ms>,"type":"message","role":"assistant",
 "status":"completed",                     // or "incomplete"
 "content":[{"type":"output_text","text":"...","providerData":{"annotations":[]}}],
 "providerData":{"model":"hy4-flash-free","requestModelId":"hy4flash-free",
                 "requestModelName":"Hy4 flash","stepSeq":1,"agent":"cli",
                 "rawUsage":{...},"usage":{...}},   // usage optional
 "sessionId":"<uuid>","cwd":"/abs/path","_meta":{...}}
```

Observed `content[].type` values: `input_text` (user) and `output_text`
(assistant). Assistant `status` was `completed` (264) or `incomplete` (12).
`providerData.rawUsage`/`usage` appear on only some assistant messages (184 of
361 sampled assistant messages carried `rawUsage`; the rest are intermediate
text steps with no model call).

#### `reasoning`

```jsonc
{"id":"<uuid>","parentId":"<uuid>","timestamp":<ms>,"type":"reasoning",
 "providerData":{"model":"hy4-flash-free","requestModelId":"hy4flash-free",
                 "requestModelName":"Hy4 flash","stepSeq":2,"agent":"cli","..."},
 "content":[],
 "rawContent":[{"type":"reasoning_text","text":"..."}],
 "sessionId":"<uuid>","cwd":"/abs/path","_meta":{...}}
```

The reasoning text is in `rawContent[].text` with `type: "reasoning_text"`;
`content` is an empty array. Do not look for `content[].text` here.

#### `function_call`

```jsonc
{"id":"<uuid>","parentId":"<uuid>","timestamp":<ms>,"type":"function_call",
 "providerData":{"model":"hy4-flash-free","stepSeq":1,"agent":"cli",
                 "codebuddy.ai/toolMode":"cli",
                 "argumentsDisplayText":"...", "reasoning":"...",
                 "rawUsage":{...},"usage":{...}},   // rawUsage optional
 "callId":"chatcmpl-tool-<32hex>",
 "name":"Read",                                  // observed: Bash, Read, Grep, Write, DeferExecuteTool, ToolSearch
 "arguments":"{\"file_path\":\"README.md\",\"limit\":20}",   // a JSON *string*
 "sessionId":"<uuid>",
 "message":{"usage":{"input_tokens":123,"output_tokens":45,"total_tokens":168}},
 "cwd":"/abs/path","_meta":{...}}
```

Two usage surfaces co-exist on a tool call: `providerData.rawUsage` /
`providerData.usage` (same shape as assistant messages) and a compact
`message.usage` (`input_tokens`, `output_tokens`, `total_tokens`). Prefer
`providerData.rawUsage` when present; fall back to `message.usage`. Do not sum
both — they describe the same model call.

`arguments` is a JSON-encoded **string**, not an object; decode it once.

#### `function_call_result`

```jsonc
{"id":"<uuid>","parentId":"<uuid>","timestamp":<ms>,"type":"function_call_result",
 "name":"Read",
 "callId":"chatcmpl-tool-<32hex>",               // pairs with function_call.callId
 "status":"completed",                            // or "incomplete"
 "output":{"type":"text","text":"..."},           // output.type observed only "text"; text non-empty
 "providerData":{"toolResult":{"title":"...","context":["..."],
                 "rawResponse":{...},"renderer":{...},"content":"..."},
                 "model":"...","arguments":"..."},
 "sessionId":"<uuid>","cwd":"/abs/path","_meta":{...}}
```

Pair calls and results **by `callId`**, not by adjacency: a turn may emit
several `function_call` records followed by their results (observed groups of
1–2 calls, and larger batches). `status` was `completed` (1185) or `incomplete`
(66) in the sample; no `error` field was observed. An unmatched call or result
must be preserved and reported as a warning, never silently dropped.

#### `summary`, `ai-title`

```jsonc
{"id":"<uuid>","timestamp":<ms>,"type":"summary","summary":"...",
 "providerData":{"source":"initial-user-message"},"_meta":{...}}

{"id":"<uuid>","timestamp":<ms>,"type":"ai-title","aiTitle":"...",
 "sessionId":"<uuid>","cwd":"/abs/path","_meta":{...}}
```

#### `context-usage`

```jsonc
{"id":"<uuid>","parentId":"<uuid>","timestamp":<ms>,"type":"context-usage",
 "contextTokens":70662,
 "usageByCategory":{"systemPrompt":2589,"conversation":27148,"tools":40610,
                    "mcp":286,"skills":29,"version":1},
 "cwd":"/abs/path"}
```

`contextTokens` is the **context-window occupancy** at that point, not the bill
for a model call. Do not fold it into `Turn.TokenUsage`. `usageByCategory` has
no canonical meta-cc field yet.

#### `file-history-snapshot`

```jsonc
{"timestamp":<ms>,"type":"file-history-snapshot","messageId":"<uuid>",
 "isSnapshotUpdate":false,"snapshot":{"messageId":"<uuid>","trackedFileBackups":{}},
 "cwd":"/abs/path","_meta":{...}}
```

No `id`, no `sessionId`. The payload is a snapshot pointer only.

#### `model-usage`, `turn-metrics`

```jsonc
// standalone per-model-call usage (7 records seen; newer sessions inlined it into message/function_call instead)
{"id":"<uuid>","parentId":"<uuid>","timestamp":<ms>,"type":"model-usage",
 "providerData":{"model":"hy4-flash-free","requestModelId":"...","stepSeq":1,
                 "agent":"cli","agentPurpose":"conversation",
                 "rawUsage":{...},"usage":{...}},
 "cwd":"/abs/path","_meta":{...}}

// per-turn timing
{"id":"<uuid>","timestamp":<ms>,"type":"turn-metrics","durationMs":19922,
 "tokenDelta":54160,"cwd":"/abs/path","_meta":{...}}
```

`model-usage` may duplicate usage that is also inlined on an adjacent
`message`/`function_call`. A provider that reads both must dedupe by
`providerData.messageId`/`conversationRequestId`, or it will double count.

## Tool call / result pairing

- Pair on `function_call.callId` == `function_call_result.callId`.
- The result repeats `name`; a mismatch between the paired call's `name` and the
  result's `name` is a diagnostics-worthy warning.
- Results may be batched after several calls; pairing by `callId` is the only
  safe rule.
- Unpaired calls/results are retained (as tool items with missing output/input)
  and surfaced through the shared `provider.WarningRecorder`.
- `arguments` is a JSON string; decode it to `ToolCall.Input`. An invalid JSON
  string should fail closed with the record's line number (do not invent an
  empty input object).

## Model and token usage

### Where the numbers live

| Surface | Fields |
|---|---|
| `message.providerData.rawUsage` (assistant) | `prompt_tokens`, `completion_tokens`, `total_tokens`, `prompt_tokens_details.cached_tokens`, `completion_tokens_details.reasoning_tokens`, `prompt_cache_hit_tokens`, `prompt_cache_miss_tokens`, `cache_read_input_tokens`, `cache_creation_input_tokens`, `prompt_cache_write_tokens`, `completion_thinking_tokens`, `credit`, `original_credit`, `quota`, `model_calls[]` |
| `message.providerData.usage` | `requests`, `inputTokens`, `outputTokens`, `totalTokens`, `inputTokensDetails[].cached_tokens`, `outputTokensDetails[].reasoning_tokens` |
| `function_call.providerData.rawUsage` / `.usage` | same shapes as above |
| `function_call.message.usage` | `input_tokens`, `output_tokens`, `total_tokens` |
| `model-usage.providerData.rawUsage` / `.usage` | same shapes as above |
| `context-usage.contextTokens` | context occupancy (not a token bill) |

### Model identity

- `providerData.model` — the effective model id. Observed: `hy4`, `hy4-flash-free`,
  `hy4flash-free`, `hy4std`.
- `providerData.requestModelId` / `requestModelName` — the requested model id and
  display name (for example `hy4flash-free` / `Hy4 flash`).
- Set `Session.Model` from the **first non-empty** `providerData.model`.

### Recommended canonical mapping

This is the mapping the provider implements (`internal/provider/codebuddy`,
CODEBUDDY-003); the raw field names above are the measurement, the mapping is
a decision:

| Raw field | Canonical `TokenUsage` |
|---|---|
| `prompt_tokens` | `InputTokens` |
| `completion_tokens` | `OutputTokens` |
| `prompt_tokens_details.cached_tokens` (or `prompt_cache_hit_tokens`) | `CacheTokens` |
| `completion_tokens_details.reasoning_tokens` (or `completion_thinking_tokens`) | `ReasoningOutputTokens` |
| `total_tokens` | `AggregateTokens` with `AggregateSource = "codebuddy:providerData.rawUsage.total_tokens"` |

`cached_tokens` is a **subset of `prompt_tokens`**, not an additional input
bucket; keep it in `CacheTokens` and do not add it to `InputTokens`.
`total_tokens` is an opaque provider total; do not reinterpret it as input.

Prefer `rawUsage`; use `usage` only as a fallback. They are two renderings of
the same call and summing them double counts. Missing usage stays at the zero
value. A non-numeric usage value must fail closed with the record's line number.

**Usage is shared across all records of one model step.** Every record produced
by the same model call (`reasoning`, `message`, each `function_call`, each
`function_call_result`) carries the same `providerData.messageId` and
`providerData.stepSeq`, and the usage fields may be attached to only one of them
(often whichever record happened to carry the billing payload). Count a step's
usage **once per `providerData.messageId`** (equivalently, per `stepSeq` within a
turn); summing every record that carries a `rawUsage`/`usage` field multiplies
the total. The same caution applies to `model-usage` records, which may repeat
an inlined step's usage.

### Provider implementation (CODEBUDDY-003)

The provider materializes the mapping above as follows:

- **Per-turn usage** — each deduped step is added to the open turn's
  `Turn.TokenUsage` (the turn opened by the preceding `message` with
  `role: "user"`). A usage-bearing record that arrives with no turn open is
  still counted at the session level; no turn is invented for it.
- **Session usage** — `Session.TokenUsage` is the same deduped sum over the
  whole transcript, so `query_sessions` and the `tokens` signal report the
  cumulative total without re-summing records.
- **Aggregate provenance** — `AggregateSource` names the surface the opaque
  total came from: `codebuddy:providerData.rawUsage.total_tokens` when
  `rawUsage` was used, `codebuddy:providerData.usage.totalTokens` or
  `codebuddy:message.usage.total_tokens` for the fallbacks. The aggregate is
  session/turn metadata; `providerrecords.Normalize` deliberately does not
  re-emit it as a per-turn input/output count.
- **Model** — `Session.Model` is the first non-empty `providerData.model`
  (fixture: `hy4-flash-free`).
- **Title** — the first non-empty value in the documented priority
  `ai-title.aiTitle` → `summary.summary` →
  `session-meta.meta["codebuddy.ai/sessionTitle"][].aiTitle`.
- **Fail-closed** — a non-numeric usage value (for example
  `"prompt_tokens": "1200"`) is never coerced to zero: the transcript parse
  fails with the transcript path, the offending field name, and the physical
  line number. The listing path records that diagnostic on the shared
  `provider.WarningRecorder` and skips only the corrupt session.

### Token signal projection

`query_session_signals(type="tokens", provider="codebuddy")` needs **no
CodeBuddy-specific jq branch**. The handler's filter
`select(.type == "assistant" and has("message")) | select(.message | has("usage"))`
runs over the shared canonical records produced by
`providerrecords.Normalize`, which builds `message.usage` from
`Turn.TokenUsage` and `message.model` from `Session.Model` — the same path
Codex and agy use. The fixture's two turns therefore return two assistant
records carrying `input_tokens` / `output_tokens` / `cache_tokens` /
`reasoning_output_tokens` per turn (session totals 3700/260/1792/76).

## Session metadata (derived, since there is no DB)

| `Session` field | Source | Rule |
|---|---|---|
| `ID` | file name / `sessionId` | UUID from `<sessionId>.jsonl`; lexical validation |
| `CWD` | first non-empty `cwd` on a content record | `session-meta` has no `cwd` |
| `Title` | `ai-title.aiTitle` → `summary.summary` → `session-meta.meta["codebuddy.ai/sessionTitle"][].aiTitle` | first non-empty in that order; empty stays empty |
| `Model` | first non-empty `providerData.model` | see above |
| `CreatedAt` | first record `timestamp` | epoch milliseconds → `time.Time` |
| `UpdatedAt` | last record `timestamp` | must **not** be equated with `CreatedAt` |
| `TokenUsage` | sum of per-turn usage | see mapping |
| `Status` / `Archived` | — | **unknown**; no status/archive field was observed. Do not coerce to `active`/`false` as if measured |
| `SourceKind` / `ModelProvider` | — | **unknown**; no such column/field exists |
| `ParentThreadID` / `Lineage` / `IsSubagent` | `session-meta.meta.forkedFrom` (rare) | Not a complete lineage model; leave at the zero/unknown value rather than inventing parent/nesting semantics |

`CreatedAt` and `UpdatedAt` are genuinely distinct for multi-turn sessions: the
first line is a `session-meta` envelope and the last content record is later.
Never set both from one value (the agy `CreatedAt = UpdatedAt` defect).

## Project boundary

Filter sessions by **exact physical-path comparison** of the session's `cwd`
against the provider's working directory (the MCP server's cwd or an explicit
`working_dir`/`cwd`). Use the shared `internal/locator/path` physical-path rule.
Do **not** match by substring (`%meta-cc%`), which pulls in worktree sessions
that merely share a name (the agy `gap-agy-project-boundary-exact-path` defect).
A session whose `cwd` cannot be resolved is kept as unknown rather than guessed
at.

## Host registration

CodeBuddy reads MCP servers from `~/.codebuddy/.mcp.json`:

```jsonc
{
  "mcpServers": {
    "<name>": {
      "type": "stdio",
      "command": "node",
      "args": ["/abs/path/to/meta-cc-mcp"],
      "env": { "META_CC_HOST": "codebuddy" }
    }
  },
  "disabledMcpServers": []
}
```

Observed entries use `type: "stdio"` and an optional `print: true` flag. No
CodeBuddy-set host environment variable was observed, so the registration must
pin `META_CC_HOST=codebuddy` explicitly; otherwise an omitted-provider query
falls back to the default provider instead of CodeBuddy.

CodeBuddy's plugin surface uses zip marketplaces recorded in
`plugins/known_marketplaces.json`; no plugin manifest format has been confirmed
for this host. A `.codebuddy-plugin/` asset must not be fabricated before that
mechanism is measured (tracked in `CODEBUDDY-007`). All server diagnostics must
go to **stderr**; a strict stdio client discards a server that writes a
non-JSON line to stdout.

## Versioning and unknowns

**There is no version or schema marker in the transcript.** No record carries a
schema version, and no `version` field appears in any observed record type. The
host binary version (`2.191.1`) is recorded in the live-process registry only
and is not a transcript schema version. The provider must treat the schema as
**version unknown**. If a future host introduces a marker, it is a new finding,
not an inference from this document.

Explicit unknowns (do not fill these with guesses):

| Unknown | Why it matters | Current handling |
|---|---|---|
| Transcript schema version | No marker exists; shapes may drift between host releases | Treat as unknown; fail closed on shape violations with line numbers |
| `status` / `archived` semantics | No status/archive field observed | Leave `Session.Status`/`Archived` at zero; capability/error text must say so, not misclassify CodeBuddy as having metadata |
| `source_kind` / `model_provider` | No such field exists | Leave zero; do not map from `agent` |
| Parent/lineage/nesting/subagent model | Only rare `forkedFrom`; no nesting depth | Leave lineage zero/unknown; no subagent inference |
| `forkedFrom` semantics | One occurrence; relation to parent session id unverified | Preserve as raw metadata only; do not project as `ParentThreadID` yet |
| `storeId` semantics | One variant; opaque `agent-<uuid>` | Not projected |
| `contextWindow` / `contextTokens` semantics | Context occupancy, not a bill; exact lifecycle unverified | Not folded into `TokenUsage` |
| `_meta.traceparent` / `baggage` | OpenTelemetry tracing, per-request | Ignored by history parsing |
| `__codebuddyLocal` | Local UI state (`sensitiveUserInputReviewed`) | Ignored |
| `providerData.model_calls[]`, `quota`, `credit`, `original_credit` | Billing/retry details; units and semantics unverified | Not projected; raw usage retained only for the fields mapped above |
| `file-history/<id>/<blob>@v<N>` format | Separate snapshot store, not transcript | Not modeled |
| `traces/` format | Separate agent/worker trace format | Not modeled |
| `local_storage/entry_*.info` format | UI state | Not modeled |
| `history.jsonl` | Prompt log only (no session/turn linkage) | Intentionally unused |
| `message.usage` vs `providerData.rawUsage` divergence | Both observed; may disagree across host versions | Prefer `rawUsage`; never sum |
| Truncated/error variants | Only `status: "incomplete"` observed; no `error` field | Preserve result text; report status; do not invent an error payload |
| Plugin manifest format | Marketplace is zip-based; no manifest precedent | Do not fabricate; document the boundary (`CODEBUDDY-007`) |

## Downstream contract

`CODEBUDDY-002` and later provider work must be implementable and regression
testable using **only**:

- [`tests/fixtures/codebuddy/session-basic.jsonl`](../../tests/fixtures/codebuddy/session-basic.jsonl)
  — a multi-turn, synthetic transcript covering user/assistant messages,
  reasoning, paired tool call/result (including an `incomplete` result), token
  and model fields, metadata records, and an explicit unknown record type.
- [`tests/fixtures/codebuddy/conversation-schema.json`](../../tests/fixtures/codebuddy/conversation-schema.json)
  — the machine-readable field/type/unknown contract.
- This document.

No real CodeBuddy session data is needed (or permitted) for that work.
