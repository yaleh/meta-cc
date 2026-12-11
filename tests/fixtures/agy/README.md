# agy (Google Antigravity CLI) fixtures

This directory holds the format contract for the future `agy` session provider.
It is **not** a provider implementation. The provider, locator, and parser are
tracked separately (GOAL-001); the next phase must build on these files and on
the contract section in [`docs/guides/integration.md`](../../../docs/guides/integration.md#google-antigravity-agy-integration-contract).

## Files

| File | Meaning |
|------|---------|
| `conversation-schema.json` | Verified storage schema and version identifiers: summaries DB, per-conversation SQLite DB, transcript JSONL, `stream-json` events, and the explicit unknown list. |
| `transcript-user-input-sample.jsonl` | One authorized, redacted real transcript line (`USER_INPUT`) as emitted by agy 1.5.28. |
| `session-basic.jsonl` | Synthetic multi-turn transcript fixture: two `USER_INPUT` turns with `PLANNER_RESPONSE` and `SYSTEM_MESSAGE` steps and no optional tool fields. |
| `session-tools.jsonl` | Synthetic transcript fixture: a successful tool call/result, a JSON-quoted-argument tool call that fails, and the `GENERIC`/`ERROR_MESSAGE` diagnostic pair. |

## Provenance and authorization

- **Source category:** synthetic session created by this task with
  `agy -p "Reply with: ok"` from a throwaway working directory. The prompt
  content is authored here.
- **Authorization:** the user authorized full Google Antigravity (`agy`) support
  (GOAL-001). The evidence used here is limited to that authorization's scope.
- **No pre-existing user conversation was read or copied.** No real user
  session content appears in these fixtures. Configuration and storage were
  inspected structurally only (paths, table/column names, JSON keys, row
  indices, enum values).
- **Redaction steps:** dropped the environment-specific
  `<ADDITIONAL_METADATA>` local-time block and the `<USER_SETTINGS_CHANGE>`
  model-selection block from the captured line; replaced host-specific
  absolute paths with `$HOME` / `<workspace>` placeholders; kept only
  format-bearing keys and values.
- **Version:** `agy --version` = `1.5.28`; measured 2026-12-10.

## Fixture set: `session-basic.jsonl` and `session-tools.jsonl`

These two files extend the directory from a format contract into a small,
traceable test corpus. Each record on disk is consumed by the real provider
(`internal/provider/agy`), the locator, and the MCP query path (normalized
records), never only by a fixture-only reader.

- **Source category:** synthetic transcript records authored in this task from
  the `official-bundled-doc` field and type vocabulary pinned in
  `conversation-schema.json` (`transcript.documentedFields`,
  `transcript.documentedTypes`, `transcript.documentedToolCallShape`). They are
  **not** captured wire samples: at authoring time no live
  `PLANNER_RESPONSE`/`GENERIC` line was observed because the account quota
  returned `RESOURCE_EXHAUSTED (429)`, so these files exercise the documented
  semantics only and must not be cited as a measurement of the literal line
  shape. The one captured real line remains
  `transcript-user-input-sample.jsonl`. (A live `PLANNER_RESPONSE` was later
  observed on 2026-12-11, including its model/token fields; the measured values
  are recorded in
  [`docs/reference/agy-history-model.md`](../../../docs/reference/agy-history-model.md#model-and-token-usage)
  and are not committed here.)
- **Authorization status:** the user authorized full Google Antigravity (`agy`)
  support (GOAL-001). The prompt text, tool names, paths, and timestamps in
  these files were authored here. No pre-existing user conversation was read or
  copied, and no consent-bearing corpus is included.
- **Redaction steps:** no real bytes were copied, so nothing needed masking;
  the files still follow the same hygiene as the captured sample: only
  format-bearing keys and fictional values, workspace-relative placeholder
  paths (`notes.txt`, `.`), no host paths, no credentials, no email addresses,
  no session identifiers belonging to a real user. `fixture_test.go` scans both
  files for host-path and secret markers.
- **Format version:** transcript records for `agy` 1.5.28 / contract
  `formatVersion` 2026-12-10, matching `conversation-schema.json`. The live
  contract gate is `summaries.searchSchemaVersion = 3` and
  `conversation.userVersion = 1`.
- **Field retention rationale:** each retained field is one the parser
  consumes. `step_index` groups records into turns and ids tool calls;
  `type` selects the canonical turn/item projection; `status` drives
  completed/failed/in-progress state and tool-result error flags; `created_at`
  becomes the turn/item timestamp; `content` carries user/assistant/system
  text and `GENERIC` tool output; `thinking` becomes a reasoning item;
  `tool_calls[].name`/`tool_calls[].args` become the canonical tool call
  (args may be JSON-quoted, as exercised in `session-tools.jsonl`); `error`
  carries the failed-step diagnostic; `model` sets `Session.Model` (first
  non-empty value) and `input_tokens`/`cache_read_tokens`/`output_tokens` are
  summed into the turn's canonical `TokenUsage`. Fields the contract does not
  document are omitted rather than invented; both files deliberately omit
  optional fields (`tool_calls`, `error`, `truncated_fields`) where the record
  type does not need them.

## Field evidence

Every field the parser may consume must have an evidence source. Vocabulary:
`official-bundled-doc` (documentation shipped by agy under
`~/.gemini/antigravity-cli/builtin/` or its bundled tool descriptions),
`official-cli` (behaviour measured by running `agy`), and `authorized-sample`
(captured from our own synthetic session).

| Field | Evidence | Notes |
|-------|----------|-------|
| `step_index` | `authorized-sample`, `official-bundled-doc` | 0-based; numeric in the captured line. |
| `source` | `authorized-sample`, `official-bundled-doc` | `USER_EXPLICIT` observed; source enum also names `USER_IMPLICIT`. |
| `type` | `authorized-sample`, `official-bundled-doc` | `USER_INPUT` observed; documented vocabulary: `USER_INPUT`, `PLANNER_RESPONSE`, `SYSTEM_MESSAGE`, `GENERIC`, `ERROR_MESSAGE`. |
| `status` | `authorized-sample`, `official-bundled-doc` | `DONE` observed; documented vocabulary includes `ERROR`, `RUNNING`, `CLEARED`. |
| `created_at` | `authorized-sample`, `official-bundled-doc` | RFC 3339 seconds UTC in the captured line. |
| `content` | `authorized-sample`, `official-bundled-doc` | Message text for user/planner/system steps; tool output on `GENERIC` steps. |
| `thinking` | `official-bundled-doc` | Planner thinking text; no sample captured. |
| `tool_calls` | `official-bundled-doc` | `PLANNER_RESPONSE` field: array of `{name, args}`; string argument values may be JSON-quoted. No sample captured. |
| `error` | `official-bundled-doc` | Error text of a failed step; no sample captured. |
| `truncated_fields` | `official-bundled-doc` | When present, read the same line from `transcript_full.jsonl`. |
| `model` | `official-bundled-doc`, `authorized-sample` | `PLANNER_RESPONSE` field naming the model for the step; live value measured 2026-12-11 (recorded in the history-model reference, not committed here). |
| `input_tokens` | `official-bundled-doc`, `authorized-sample` | `PLANNER_RESPONSE` input-token count; summed into the turn's `TokenUsage.InputTokens`. A non-numeric value fails closed with a line-numbered diagnostic. |
| `cache_read_tokens` | `official-bundled-doc`, `authorized-sample` | `PLANNER_RESPONSE` cached-input count; maps to `TokenUsage.CacheTokens`. |
| `output_tokens` | `official-bundled-doc`, `authorized-sample` | `PLANNER_RESPONSE` output-token count; summed into the turn's `TokenUsage.OutputTokens`. |

Storage fields and observed enum numbers are recorded in
`conversation-schema.json` and verified against the live store by
`internal/provider/agy/fixture_contract_test.go`.

## Unknowns (do not fabricate)

- The literal `PLANNER_RESPONSE` and `GENERIC` transcript line shape was not
  observed at authoring time: every model turn was blocked by
  `RESOURCE_EXHAUSTED (429)` with a reported reset at
  **2026-12-13T23:25:37Z**. A `PLANNER_RESPONSE` was later observed on
  2026-12-11 (its model/token fields are measured in the history-model
  reference above); the synthetic fixtures remain authored records, not wire
  samples, and `GENERIC` is still authored.
- SQLite BLOB payloads are protobuf; field names and encoding are undocumented.
  Use the transcript JSONL rather than guessing protobuf field numbers.
- `tools/call` invocation **by agy's model** was not observed for the same quota
  reason. Discovery (`initialize`, `tools/list`, schema files) is verified, and
  a probe-side read-only `tools/call` over the same registered row (from the
  measured spawn cwd) returned `probe:contract-ok`.
- Plugin-scoped MCP activation and IDE app-data layout were not measured.

## Consumption rule

A parser may rely on the fields above only with the stated evidence. If it
needs an unknown shape, the next phase must capture an authorized sample after
the quota resets instead of inventing a fixture.
