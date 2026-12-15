---
id: DEPLOY-001
title: "部署: 建立 plugin-src/hosts.json 单一 host 契约（claude/codex/agy/codebuddy）"
status: ready
labels:
  - deployment
  - provider
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
---
## Finding
对照实测：quay 用 `plugin/hosts.json` 作唯一 host 能力契约（`claude`/`codex`/`agy`/`codebuddy` 的 invocation、skills 集合与投递、MCP 注册位置、userInstall、dev 通道、verify 命令与 0/1/3 退出码），`host-doctor.ts`（机器状态）与 `host-parity-check.ts`（仓库状态）都读它，消除了三处声明漂移（15/12/1 skills）。meta-cc 目前四 host 的部署逻辑散在 `plugin-src/{.mcp.json,mcp_config.json,.codebuddy-mcp.json}`、`scripts/install/install-{mcp,agy-mcp,codebuddy-mcp}.sh`、`scripts/install/configure-codex-dev.py` 与 `internal/config/provider.go:18-31` 中，没有单一声明源。

## Proposal
新增 `plugin-src/hosts.json`，按 quay 的形状声明四个 host：config path/scope、是否支持 project-scoped MCP、skills 投递、正式注册位置、dev 通道类型、verify 命令与退出码；让 host 常量、安装脚本的默认路径与工具描述从它派生或至少被测试钉住。

## Plan
1. 实测四 host 的注册文件与能力（含 agy 是否真的支持 project scope——quay 实测忽略）。
2. 编写 `plugin-src/hosts.json`（含 `_why` 与逐 host `config/userInstall/devChannel/verify/docs`）。
3. 加一致性测试：声明中的 host 与 `config.ValidHosts()`、`selection.Names()` 对齐；缺失字段 fail-closed。
4. 在 `docs/guides/adding-a-coding-agent.md` §14 与 installation/integration 文档链接该文件。

## Acceptance Criteria
- [ ] 四个 host 全部声明，每 host 的 config/scope/dev/verify 可机器读取。
- [ ] 声明的 host 集与运行时 `ValidHosts()`/`selection.Names()` 一致；未知/缺字段 fail-closed。
- [ ] 安装脚本不再硬编码与声明冲突的路径（或有测试钉住）。

## Definition of Done
- [ ] 新增 host 或改部署形态时只需改一处声明（`plugin-src/hosts.json`），且有测试防止与 `ValidHosts()`/`selection.Names()` 漂移。

## Touches
- plugin-src/hosts.json (new)
- internal/config/provider_test.go
- internal/provider/selection/selection_test.go
- docs/guides/installation.md
- docs/guides/adding-a-coding-agent.md
- tasks/DEPLOY-001.md