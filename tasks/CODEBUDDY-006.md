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
- [ ] status/archived 过滤可用或报错文案准确，不再把 codebuddy 误归入无元数据。
- [ ] `limit>0` 查询走有界分页，不再全语料扫描。
- [ ] 边界为精确物理路径匹配；FTS 失效由 transcript size/mtime 驱动。

## Definition of Done
- [ ] 四个共享能力在 codebuddy 上具备，并修复 agy 同类缺陷（共享面），有真实测试证据。

## Touches
- internal/provider/codebuddy/provider.go
- internal/mcp/executor/querysessions/filter.go
- internal/mcp/executor/querysessions/sessions.go
- internal/locator/path/physicalpath.go
- internal/ftsindex/source_meta.go
- tasks/CODEBUDDY-006.md