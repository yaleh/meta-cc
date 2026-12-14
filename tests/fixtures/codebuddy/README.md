# CodeBuddy fixtures

This directory holds the format contract for the `codebuddy` session provider.
It is **not** a provider implementation. The locator/parser/provider work
(`CODEBUDDY-002` onward) is expected to build on these files and on
[`docs/reference/codebuddy-history-model.md`](../../../docs/reference/codebuddy-history-model.md)
without reading any real CodeBuddy session.

## Files

| File | Meaning |
|------|---------|
| `conversation-schema.json` | Machine-readable contract: root and override, project-directory encoding, every observed record type and its fields, tool pairing, usage/model surfaces, canonical mapping, host registration, and the explicit unknown list. Also carries `expectedFixtureReadings` for regression assertions. |
| `session-basic.jsonl` | One synthetic, multi-turn session (28 records): two user turns, reasoning, assistant text, four tool calls (three paired, one intentionally unmatched), a completed and an incomplete tool result, token/model fields, a duplicated `model-usage` step, metadata records (`session-meta`, `ai-title`, `summary`, `context-usage`, `file-history-snapshot`, `turn-metrics`), and one explicit synthetic unknown record type. |

## Provenance and authorization

- **Source category: synthetic.** Every value in `session-basic.jsonl` was
  authored in this task from the *shapes* measured on the host (key names, value
  types, enum values, pairing relationships, epoch-millisecond timestamps). **No
  real session bytes were copied.** There is therefore nothing to mask and no
  user conversation content in these files.
- **Authorization:** this task (`CODEBUDDY-001`) exists to establish the
  CodeBuddy data contract before provider implementation. The host was inspected
  structurally only: directory names, JSON key sets, value types, and
  distributions. User text, prompts, tool output, and absolute host paths from
  real sessions were not transcribed.
- **Redaction / hygiene:** the fixture uses a fictional workspace
  (`/workspace/example-project`), fictional session and record UUIDs, fictional
  tool arguments/output, and fictional tracing headers. It contains no host
  paths (`/home/...`, `/data/...`), credentials, email addresses, or real session
  identifiers.
- **Version:** CodeBuddy host `2.191.1`, measured 2026-12-14. The transcript
  itself carries **no schema/version marker**; see the unknown list below.

Because the fixture is synthetic and self-contained, it needs no cleanup
registration: there is no real user data to scrub. The existing
`scripts/checks/check-fixtures.sh` only warns about top-level unused fixtures
and does not require a per-directory entry; the provider tests added by
`CODEBUDDY-002` will reference these files through `testutil.LoadFixture`.

## What the fixture exercises

| Concern | Records |
|---|---|
| Session envelope / metadata variants | 3 `session-meta` (`meta`, `contextWindow`, embedded `sessionTitle`) |
| Two user turns | `message`/`role=user` at turn 1 (no `parentId`) and turn 2 (with `parentId`) |
| Assistant text + status | 3 `message`/`role=assistant`, all `status=completed` |
| Reasoning text location | 4 `reasoning` records; text in `rawContent[].reasoning_text`, `content` empty |
| Tool call/result pairing | `callId` `…0001` (Read), `…0002` (Bash), `…0004` (Bash, `status=incomplete`) |
| Unpaired call warning | `function_call` `ToolSearch` with callId `…0003` and **no** result |
| Arguments are a JSON string | all `function_call.arguments` values |
| Usage on a message step | step `M1` on the assistant message, repeated as `message.usage` on a tool call |
| Usage on a tool-call step | step `M2` on a `function_call`, duplicated by a `model-usage` record |
| Usage on the final assistant step | step `M3B` on the final assistant message |
| Model identities | `hy4-flash-free`, `hy4`, `hy4std` (first non-empty wins) |
| Context occupancy (not a bill) | `context-usage.contextTokens=4200` |
| File snapshot marker | 2 `file-history-snapshot` (no `id`, no `sessionId`) |
| Per-turn timing | 2 `turn-metrics` |
| Unknown record preservation | `synthetic-unknown-record` (explicitly synthetic) |

The one unmatched call and the one `incomplete` result are intentional: both are
valid states the provider must preserve and report rather than drop.

## Expected readings

`conversation-schema.json` → `expectedFixtureReadings` is the authoritative set
of assertions. In brief, a correct parser sees:

- session `0b7c9d10-2e3f-4a5b-8c6d-7e8f90123456`, cwd `/workspace/example-project`,
  title `Fixture: multi-turn tool call`, model `hy4-flash-free`, 2 turns;
- 4 tool calls, 3 results, 1 unmatched call, 1 incomplete result, 1 unknown
  record;
- session token totals after deduping by `providerData.messageId`:
  `input=3700 output=260 cache=1792 reasoning=76 aggregate=3960`.

The `model-usage` record repeats step `M2`'s usage. A parser that counts it
again produces `input=5300 output=380 …` and must be treated as a regression.

## Versioning and unknowns

The transcript has no schema version (see the reference document and
`conversation-schema.json` → `unknowns`). No status/archived, source-kind,
model-provider, nesting, or subagent fields were observed. The fixture does not
invent values for them; a provider must leave those canonical fields at their
zero/unknown value and say so in capability/error text rather than guess.
