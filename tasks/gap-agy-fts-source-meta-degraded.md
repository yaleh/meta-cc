---
id: gap-agy-fts-source-meta-degraded
title: "agy: FTS 失效指纹退化为 UpdatedAt（Extensions 无 path）"
status: ready
labels:
  - gap
  - agy
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - gap-agy-summaries-metadata-columns-unread
goal_ac: AC-001
---
## Finding
`internal/ftsindex/source_meta.go:24` 只读取 `Extensions.path`（Claude）与 `rollout_path`（Codex）并 `os.Stat` 取 size/mtime；agy 的 `Extensions` 只有 `{"app_data_dir":"antigravity-cli","source":"agy:<id>"}`（`internal/provider/agy/provider.go:388-389`），没有 path，因此索引失效判定退化为 `UpdatedAt`，丢失文件 size/mtime 指纹。

## Proposal
在 agy `Session.Extensions` 中记录 transcript（及可选的 conversation DB）绝对路径；`DefaultSourceMeta` 对 agy 使用该路径的 size/mtime；保留 UpdatedAt 作为无文件时的回退。

## Plan
1. 在 `sessionFromRow`/`sessionFromFiles` 写入 `path`（transcript 路径）。
2. 扩展 `DefaultSourceMeta` 的 provider 分支（或用通用 `path` 字段）。
3. 加测试：修改 transcript 后 size/mtime 变化触发 reindex；路径缺失时回退 UpdatedAt。
4. 更新 `docs/reference/agy-history-model.md` 的 Extensions 说明。

## Acceptance Criteria
- [x] agy 会话的 FTS SourceMeta 含真实 path/size/mtime。
- [x] 修改 transcript 后索引能按文件指纹失效；缺失路径时回退 UpdatedAt。
- [x] 测试覆盖两种分支。
- [x] 文档与实现一致。

## Definition of Done
- [x] agy 的索引失效语义与 Claude/Codex 对齐。
- [x] 测试在干净 checkout 可重复。

## Touches
- tasks/gap-agy-fts-source-meta-degraded.md
- internal/provider/agy/provider.go
- internal/provider/agy/provider_test.go
- internal/ftsindex/source_meta.go
- internal/ftsindex/source_meta_test.go
- docs/reference/agy-history-model.md

## ADR-007 Dark Axis
该轴仍暗,理由:本任务仅补齐 agy FTS 失效指纹的文件路径，未改动分层依赖，无可测 L_D/L_G 读数。