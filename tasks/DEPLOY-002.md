---
id: DEPLOY-002
title: "部署: 仓库内 dev 版本标记与 Claude dev marketplace（与正式版隔离）"
status: ready
labels:
  - deployment
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - DEPLOY-001
---
## Finding
quay 的 `VERSION=0.37.0` 但仓库内 `plugin/.claude-plugin/plugin.json`、`delivery-manifest.json`、`.codex-plugin/plugin.json` 均为 `0.37.0-dev`；dev 工作区 `.claude/settings.json` 启用 `quay@quay-dev`，消费端 user scope 才是 `quay@quay`。meta-cc 的 `internal/version/release.json=3.10.0`，`plugin-src/.claude-plugin/plugin.json`/`marketplace.json` 同值，无 dev 标记与 dev marketplace，无法区分"仓库 dogfood 版本"和"用户安装的正式版本"。

## Proposal
在仓库侧引入 dev 版本标识（如 `3.11.0-dev`，与正式 `release.json` 分离）+ `meta-cc@meta-cc-dev` dev marketplace 声明；dev 工作区 `.claude/settings.json` 启用 dev plugin，正式安装仍走 marketplace tag。版本同步检查需允许 dev 后缀而非把它判为漂移。

## Plan
1. 确定 dev 版本策略（独立 dev 载体 vs 由 release 版本派生 `-dev`），写进 `hosts.json`。
2. 添加 dev marketplace/manifest 声明，并在 `.claude/settings.json` 启用（仅本仓库）。
3. 更新 `scripts/hooks/check-version-sync.sh`、`internal/release/consistency_test.go`、`bump-plugin-version.sh`：正确区分 dev 与正式版本面。
4. 测试：dev manifest 带 `-dev`、正式 manifest 不带；check-docs/version-sync 通过。

## Acceptance Criteria
- [ ] 仓库 dev 清单与正式发布清单可机械区分，且各自版本载体一致。
- [ ] dev 工作区启用 dev channel，消费端文档只描述正式 channel。
- [ ] 版本一致性检查不把 `-dev` 误判为漂移，也不允许正式版本带 `-dev`。

## Definition of Done
- [ ] 在同一 checkout 内同时存在可识别的 dev 与 release 两种插件身份，互不覆盖。

## Touches
- .claude/settings.json
- plugin-src/.claude-plugin/marketplace.json
- plugin-src/.claude-plugin/plugin.json
- scripts/hooks/check-version-sync.sh
- internal/release/consistency_test.go
- scripts/release/bump-plugin-version.sh
- tasks/DEPLOY-002.md