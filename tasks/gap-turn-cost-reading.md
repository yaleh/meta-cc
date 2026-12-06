---
id: gap-turn-cost-reading
title: "meta-cc turn-cost reading: per-turn wall time, repeated-command
  fingerprints, and explicit not-measured model time"
status: ready
labels:
  - gap
parent: null
children: []
extra: {}
---
## Finding
Long-session cost attribution is currently manual. meta-cc exposes tool counts and token usage, but not per-turn wall time or repeated-command fingerprints; a 2026-12-06 3-hour analysis needed manual timestamp joins and command-preview reading to separate repeated forensics from real execution, and could not measure model time at all. Without a turn-level reading, "this turn took 2000 seconds" cannot be decomposed into waiting, tool execution, repeated polling, and unmeasured model time.

## Proposal
Add a read-only turn-cost query to meta-cc. For a session and time window, return one row per assistant turn with: user_ts, first_tool_ts, last_tool_ts, next_user_ts, tool counts by name, normalized-command duplicate groups (count plus the first raw example), assistant output tokens, cache_read tokens, and an explicit `NOT-EVALUATED` for any field the transcript cannot supply. Report the unmeasured gap as `not-measured`; never assign it to model reasoning.

## Plan
- Add `internal/query/turncost` with a pure projection over transcript entries, plus tests.
- Normalize commands by removing paths, timestamps, pids, and run ids before hashing; preserve the first raw command as the group example.
- Wire the projection into the existing query/MCP surface as a new read-only tool: schema in `internal/mcp/tools/tooldefs_query.go` (surfaced through `cmd/mcp-server/tools.go`'s `getToolDefinitions`), special-tool handler registered in `internal/mcp/executor/turncost_handler.go`; do not change existing tool outputs.
- Reuse `internal/turnindex` for turn numbering and tool-call timestamps instead of re-deriving them.
- Fixtures: no tools; three identical `git status` calls; missing timestamps; a turn with only server-tool use. Golden-compare existing query outputs to prove no drift.

## AC
- [ ] The new query returns one row per assistant turn with user_ts, first_tool_ts, last_tool_ts, next_user_ts, tool_counts, duplicate_command_groups, output_tokens, cache_read; a missing field is `NOT-EVALUATED`, never 0.
- [ ] Duplicate groups are computed on normalized commands and include count plus the first raw example; a fixture with three identical `git status` calls returns one group with count 3.
- [ ] A fixture with no tool calls returns `tool_counts:{}` and a measured user-to-next-user wall time, with `model_ms: not-measured`.
- [ ] Existing query tool outputs are byte-identical on the existing fixtures (golden compare), and the meta-cc suite passes.
- [ ] The tool is callable through the MCP server and its schema is registered in `tools.go`.

## DoD
The turn-cost query is callable from MCP, returns the documented shape, distinguishes measured wall time from unmeasured model time, and is covered by fixtures; no existing query output changes.

## Touches
- `cmd/mcp-server/executor_phase25_cleanup_test.go`
- `cmd/mcp-server/handlers_query_test.go`
- `cmd/mcp-server/tools_test.go`
- `internal/mcp/executor/corpus_tolerance_test.go`
- `internal/mcp/executor/turncost_handler.go`
- `internal/mcp/tools/tooldefs_query.go`
- `internal/mcp/tools/tools_test.go`
- `internal/turnindex/turnindex.go`
- `internal/query/turncost/turncost.go`
- `internal/query/turncost/turncost_test.go`
- `tasks/gap-turn-cost-reading.md`