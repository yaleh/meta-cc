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
- [x] The new query returns one row per assistant turn with user_ts, first_tool_ts, last_tool_ts, next_user_ts, tool_counts, duplicate_command_groups, output_tokens, cache_read; a missing field is `NOT-EVALUATED`, never 0.
- [x] Duplicate groups are computed on normalized commands and include count plus the first raw example; a fixture with three identical `git status` calls returns one group with count 3.
- [x] A fixture with no tool calls returns `tool_counts:{}` and a measured user-to-next-user wall time, with `model_ms: not-measured`.
- [x] Existing query tool outputs are byte-identical on the existing fixtures (golden compare), and the meta-cc suite passes.
- [x] The tool is callable through the MCP server and its schema is registered in `tools.go`.

## DoD
The turn-cost query is callable from MCP, returns the documented shape, distinguishes measured wall time from unmeasured model time, and is covered by fixtures; no existing query output changes.

## Evidence
- `go test ./internal/query/turncost/...` PASS: no-tools wall time+model_ms, three identical git status → one group count 3, missing timestamps → NOT-EVALUATED, server-tool-only turn, JSON shape (tool_counts {} / groups []).
- `go test ./cmd/mcp-server/ -run 'TestQueryTurnCostToolRegisteredAndCallable|TestExistingQueryOutputsGolden'` PASS: schema registered via getToolDefinitions() and callable through the executor; existing query_session_content / query_session_signals / query_file_activity output byte-identical to golden.
- `go test ./internal/mcp/tools/... ./internal/mcp/executor/... ./internal/turnindex/...` PASS (incl. registry/schema drift gates and corpus-tolerance classification).
- `go test ./internal/release/ ./internal/mcp/dispatch/ ./internal/mcp/tools/ ./cmd/mcp-server/` PASS after updating every 18-tool count surface (README counts + category breakdown, CLAUDE.md, docs/guides/{integration,mcp}.md, docs/reference/features.md catalog, docs/DOCUMENTATION_MAP.md, packaged marketplace/plugin manifests). The prior fan-in red was this tool-count drift (4 failures), not the reported `query_session_signals` io_error line — that line is an expected-failure path inside a passing test.

## ADR-007 dark axis
该轴仍暗,理由:新增只读查询，未改变既有模块依赖与分层结构，无可测 L_D/L_G 读数

## Touches
- `.claude-plugin/marketplace.json`
- `CLAUDE.md`
- `README.md`
- `cmd/mcp-server/executor_phase25_cleanup_test.go`
- `cmd/mcp-server/handlers_query_test.go`
- `cmd/mcp-server/tools_test.go`
- `docs/DOCUMENTATION_MAP.md`
- `docs/guides/integration.md`
- `docs/guides/mcp.md`
- `docs/reference/features.md`
- `internal/mcp/dispatch/dispatch_test.go`
- `internal/mcp/executor/corpus_tolerance_test.go`
- `internal/mcp/executor/turncost_handler.go`
- `internal/mcp/tools/tooldefs_query.go`
- `internal/mcp/tools/tools_test.go`
- `internal/turnindex/turnindex.go`
- `internal/query/turncost/turncost.go`
- `internal/query/turncost/turncost_test.go`
- `plugin-src/.claude-plugin/marketplace.json`
- `plugin-src/.claude-plugin/plugin.json`
- `tasks/gap-turn-cost-reading.md`

## Blocker

**2026-12-06T14:51:25.862Z — worker 未落地（exited-not-landed）**

- 未落地原因：step=suite: 2026/12/06 22:51:20 ERROR tool execution failed tool_name=query_session_signals error="failed to get query files: failed to locate current session: no sessions found for project \"/data/home/yale/work/meta-cc-worktrees/gap-turn-cost-reading/cmd/mcp-server\" (hash: -data-home-yale-work-meta-cc-worktrees-gap-turn-cost-reading-cmd-mcp-server): checked transcript roots: claude=/tmp/TestQueryToolsDoNotUseCLI259529770/001/.claude/projects (project-hash), codex=/tmp/TestQueryToolsDoNotUseCLI259529770/002/codex-home/sessions" error_type=io_error
- run_id：wk-prod-anchor
- session_id：6b0f3b39-c310-4e9b-9474-f7fb90182665
