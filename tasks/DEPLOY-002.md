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
- [x] 仓库 dev 清单与正式发布清单可机械区分，且各自版本载体一致。
- [x] dev 工作区启用 dev channel，消费端文档只描述正式 channel。
- [x] 版本一致性检查不把 `-dev` 误判为漂移，也不允许正式版本带 `-dev`。

## Definition of Done
- [x] 在同一 checkout 内同时存在可识别的 dev 与 release 两种插件身份，互不覆盖。

## Verification

版本策略（Plan step 1，已写入 `plugin-src/hosts.json` 的 `hosts.claude.devChannel`）：**派生式** dev 版本 = `internal/version/release.json` 的版本 + `-dev`。两类载体互不共享文件：
- RELEASE（消费端）：根 `.claude-plugin/marketplace.json`（`name=meta-cc-marketplace`）、`internal/version/release.json`、Codex/agy 清单 —— 裸 `3.10.0`，永不带 `-dev`。
- DEV（本 checkout）：`plugin-src/.claude-plugin/{plugin,marketplace}.json`（`name=meta-cc-dev`）——`3.10.0-dev`，由提交的 `.claude/settings.json` 启用 `meta-cc@meta-cc-dev`。

所有读数在 worktree `task/DEPLOY-002`（实现提交 c4b9cd6）上取得。

AC1（dev 与 release 清单可机械区分、各自载体一致）：
- `go test ./internal/release/ -run 'TestPluginManifestVersionsMatchReleaseVersion|TestVersionChannelPredicates'` → PASS。测试把 release 载体断言为裸版本、dev 载体断言为 `<release>-dev`，并断言 marketplace 名分别为 `meta-cc-marketplace` / `meta-cc-dev`。
- 负控：把 dev 载体临时改回裸 `3.10.0` → 测试以 `dev-channel version drift: ... = "3.10.0", ... derived dev version is "3.10.0-dev"` 失败（随后用备份恢复）。
- `bash scripts/release/bump-plugin-version.sh --version 3.10.1 --non-interactive` → release 载体写入 `3.10.1`、dev 载体写入 `3.10.1-dev`，脚本末尾 fail-closed 校验输出 `✓ release surfaces agree on 3.10.1; dev surfaces agree on 3.10.1-dev`（随后用备份恢复原值）。

AC2（dev 工作区启用 dev channel；消费端文档只描述正式 channel）：
- `.claude/settings.json` 含 `"meta-cc@meta-cc-dev": true`；`plugin-src/.claude-plugin/marketplace.json` 的 `name=meta-cc-dev` 且 `plugins[0].name=meta-cc`，故该 id 可解析。
- `go test ./internal/release/ -run TestDevChannelWiringIsConsistent` → PASS；同一测试断言 README.md / docs/guides/installation.md / docs/guides/integration.md 均不出现 `meta-cc-dev`。
- `claude plugin validate ./plugin-src` → `✔ Validation passed`（exit 0）。
- 机器侧注册不在仓库内：`make install-local`（`hosts.json` devChannel 声明的命令）把 `plugin-src/` 注册为 local-scope 目录 marketplace；本任务只落地仓库侧声明与启用，未改用户配置。

AC3（一致性检查不把 `-dev` 当漂移，也不允许正式版本带 `-dev`）：
- `bash scripts/hooks/check-version-sync.sh` → exit 0（dev 载体 `3.10.0-dev` 与 release `3.10.0` 均被正确分类）。
- 负控：把根 marketplace 临时改为 `3.10.0-dev` → hook 输出 `❌ release surface carries a dev suffix` 并 exit 1；同树 `go test ./internal/release/` 报 `release-channel version drift`（随后恢复）。
- `bash scripts/sync-plugin-files.sh --verify` → exit 0；其 [5/6]、[6/6] 检查已改为 release 裸版本 + dev 派生版本 + `name=meta-cc-dev` 的 fail-closed 断言。

DoD（同一 checkout 内两种身份共存、互不覆盖）：
- 两种身份由不同文件承载（见上），无共享版本载体。
- `bash scripts/publish-plugin-dist.sh --dry-run --out build/plugin-dist` → exit 0；装配树的 `.claude-plugin/plugin.json` 与 `marketplace.json` 被回写为 `version=3.10.0`、`name=meta-cc-marketplace`，且扫描不到残留 `-dev` 标记 —— dev 身份不会泄漏进消费端发布物。
- `make install-user` 与 `make bundle-release` 的拷贝同样回写 release 身份（Makefile 变更）。

该轴仍暗,理由:本任务只改插件版本载体与校验脚本，未运行 ADR-007 的 L_D/L_G 架构仪器，故不报架构读数。

## Touches
- .claude/settings.json
- plugin-src/.claude-plugin/marketplace.json
- plugin-src/.claude-plugin/plugin.json
- plugin-src/hosts.json
- scripts/hooks/check-version-sync.sh
- scripts/hooks/validate-marketplace.sh
- internal/release/consistency_test.go
- scripts/release/bump-plugin-version.sh
- scripts/release/bump-version.sh
- scripts/release/release.sh
- scripts/sync-plugin-files.sh
- scripts/publish-plugin-dist.sh
- Makefile
- tasks/DEPLOY-002.md