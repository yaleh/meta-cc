---
id: CODEBUDDY-006
title: "codebuddy: status/archived 过滤、有界分页、共享项目边界与 FTS 指纹"
status: ready
labels:
  - codebuddy
  - provider
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - CODEBUDDY-003
goal_ac: AC-002
---
## Finding
指南第 10–13 节的四个 agy parity gap 对 codebuddy 同样适用且更突出：无 summaries DB → `ListSessionsFiltered` 天然是全量扫描；`internal/ftsindex/source_meta.go:14-31` 只认 `Extensions.path`（Claude）/`rollout_path`（Codex），缺失时退化为 `UpdatedAt`；项目边界必须走 `path.PhysicalPath` 精确匹配（agy 曾因 LIKE `%meta-cc%` 误纳 worktree 会话）。

## Proposal
status/archived 过滤要么实现、要么给出按 provider 能力矩阵的准确错误文案（不得误归类）；提供稳定键集/偏移分页 `ListSessionsPage`/`FetchSessionsBounded` 并接入 query handler 的 `limit>0` 分支；项目边界统一 `path.PhysicalPath` 精确比较；codebuddy 的 `Extensions` 记录 transcript 路径，FTS 用其 size/mtime 作失效指纹、UpdatedAt 兜底。

## Plan
1. 过滤能力与文案按 provider 能力矩阵实现/修正 + 测试。
2. 有界分页接入 query handler + 测试（不同 limit/offset 稳定）。
3. 项目边界统一到 `path.PhysicalPath`，codebuddy 不另写规则 + 测试。
4. `Extensions` 写入 transcript 路径，`DefaultSourceMeta` 支持 codebuddy + 测试。

## Acceptance Criteria
- [x] status/archived 过滤可用或报错文案准确，不再把 codebuddy 误归入无元数据。
- [x] `limit>0` 查询走有界分页，不再全语料扫描。
- [x] 边界为精确物理路径匹配；FTS 失效由 transcript size/mtime 驱动。

## Definition of Done
- [x] 四个共享能力在 codebuddy 上具备，并修复 agy 同类缺陷（共享面），有真实测试证据。

## 验证记录
实现提交：`fef3b82`（worktree `/data/home/yale/work/meta-cc-worktrees/CODEBUDDY-006`，基于 `develop` `215d2de`）。2026-12-15 实测。

- AC1（能力矩阵文案，codebuddy 不误归）：`go test ./internal/mcp/executor/querysessions/ -run 'TestHandleQuerySessions_UnsupportedFilterErrorNamesRequestedProvider|TestHandleQuerySessions_Agy_StatusFilterMatchesSummaries' -v` → PASS。codebuddy 显式 `status`/`archived` 现在 fail-closed 为 `filter "status" is not supported for provider="codebuddy": CodeBuddy transcripts record no session status field; supported by provider="codex" or provider="agy"; …`（archived 同理，理由为 `record no archive field`），不再静默返回空集，也不再使用泛化的 `don't carry this metadata`。同一矩阵修复 agy 共享面误归：claude 的 `status` 报错现在明确列出 `provider="agy"` 为支持方（旧文案只写 codex/all），agy 的 `source_kind` 理由改为「值存在但按 Codex 词表校验」，agy 的 `status`/`archived` 仍可用（`TestHandleQuerySessions_Agy_StatusFilterMatchesSummaries` 非零断言）。
- AC2（limit>0 有界分页）：provider 侧 `go test ./internal/provider/codebuddy/ -run 'TestListSessionsPage|TestFetchSessionsBounded' -v` → PASS：`TestListSessionsPagePaginatesDeterministically`（5 会话、pageSize=2，分页并集 == 全量 listing，二次遍历 ID 序列一致）、`TestFetchSessionsBoundedMatchesFullListingTopN`（limit=2 == 全量 canonical top-2）、`TestFetchSessionsBoundedContinuesPastFilteredPage`（命中在后续页时继续跟 cursor）、`TestListSessionsPageRejectsInvalidCursor`（坏 cursor 报错而非静默重开）。wiring 侧 `go test ./internal/mcp/executor/querysessions/ -run 'TestHandleQuerySessions_Codebuddy_' -v` → PASS：`..._LimitUsesBoundedPath` 断言 `boundedCalls=[2]` 且全量 `ListSessions` 未被调用；`..._UnboundedArms` 覆盖无 limit / scope=session / 精确 session_id；`..._BoundedErrorBecomesWarning` 断言分页错误降级为 warning。实现为 transcript 清单（mtime DESC, path ASC）上的偏移分页，每次只完整解析一页 transcript。
- AC3（精确物理边界 + FTS size/mtime）：`go test ./internal/provider/codebuddy/ -run 'TestProjectBoundary|TestListSessionsRecordsTranscriptFingerprint' -v` 与 `go test ./internal/ftsindex/ -run TestDefaultSourceMetaCodebuddy -v` → PASS。边界沿用共享 `path.WithinProject`（`PhysicalPath` 精确比较）：`TestProjectBoundaryExactPhysicalPath`（meta-cc 命中 1，worktree/`meta-cc-other` 排除）与 `TestProjectBoundaryResolvesSymlinkedAlias`（别名拼写的 cwd 解析到同一物理项目）。FTS：两条 listing 路径都在 `Extensions["transcript_path"]` 写入绝对 transcript 路径（`TestListSessionsRecordsTranscriptFingerprint`），`DefaultSourceMeta` 对 codebuddy 取该键并指纹 size/mtime（`TestDefaultSourceMetaCodebuddyTranscriptPath`、`...TranscriptChangeInvalidates`），缺失/失效时回退 `UpdatedAt`（`...FallsBackToUpdatedAt`）；agy 的 `path` 指纹回归仍绿。
- DoD（共享面无回归）：`go build ./...` → OK；`go test ./internal/provider/... ./internal/mcp/executor/... ./internal/ftsindex/... ./internal/analysis/... ./internal/locator/... -count=1` → 全绿（含 agy/claude/codex/rawfiles/selection）。
- L_D codebuddy-shared: docLines=0 codeLines=636 testLines=570 ratio=0.000 window=develop...HEAD@fef3b82
- L_G importgraph: new_pkgs=0 production_import_edges=1 cycles=0 window=develop...HEAD@fef3b82

## Touches
- internal/provider/codebuddy/provider.go
- internal/provider/codebuddy/listing.go (new)
- internal/provider/codebuddy/provider_test.go
- internal/mcp/executor/querysessions/filter.go
- internal/mcp/executor/querysessions/filter_test.go
- internal/mcp/executor/querysessions/sessions.go
- internal/mcp/executor/querysessions/sessions_test.go
- internal/locator/path/physicalpath.go
- internal/ftsindex/source_meta.go
- internal/ftsindex/source_meta_test.go
- tasks/CODEBUDDY-006.md