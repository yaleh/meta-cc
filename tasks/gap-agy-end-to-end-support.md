---
id: gap-agy-end-to-end-support
title: 端到端验收并发布 agy 支持
status: ready
labels: []
parent: null
children: []
extra: {}
depends_on:
  - gap-agy-provider-fixtures-and-tests
  - gap-agy-native-mcp-installation
goal_ac: AC-001
---
## Proposal

在契约、provider/parser、fixture 测试和 MCP 安装配置全部完成后，做真实 agy host 的端到端验收，补齐用户文档及发布一致性校验。验证同一安装从初始化到真实 provider 查询的完整体验，并明确 MCP client 连通与 transcript provider 支持的区别。

## Plan

在隔离 agy 配置中安装 MCP 接入，启动并验证工具发现；从 agy 发起只读 meta-cc 查询，覆盖省略 provider、显式 `agy` 和 `all`。执行 provider、安装、MCP 集成、发布元数据和文档检查；修正文档中的 host badge、支持清单及安装说明，使其不夸大未经支持的官方插件/skill 能力。

## Acceptance Criteria

- [ ] agy 实际启动 meta-cc MCP，进程环境为 `META_CC_HOST=agy`，initialize/tools/list 和只读查询成功。
- [ ] 同一真实 agy MCP 实测省略 provider 选择 agy、显式 provider=agy 查询 agy 会话、provider=all 集合含 agy。
- [ ] 端到端读取至少一个经授权或官方来源的 agy 会话样本，包含工具调用/结果；不只测试连接成功或 fixture 单元测试。
- [ ] 完整相关 Go 测试、MCP/安装脚本测试和发布一致性检查通过，记录可复现命令和输出。
- [ ] README、安装和集成文档准确说明 agy 支持边界、配置步骤和数据隐私要求；技能/插件声明符合 agy 官方能力。

## Definition of Done

- [ ] 从干净或隔离配置重复完成安装、工具发现、agy 会话查询和卸载，且不覆盖无关用户设置。
- [ ] 文档与实际安装包/发布元数据一致；支持声明有端到端证据。
- [ ] 任务证据记录测试、实际 agy 查询、provider/default/all 结果以及已知限制；不得代替正常 Quay gate 自动完成 task。

## Touches

- tasks/gap-agy-end-to-end-support.md
- README.md
- docs/guides/installation.md
- docs/guides/integration.md
- docs/reference/agy-history-model.md
- internal/release/consistency_test.go
- scripts/release/pre-release-check.sh
- tests/integration/agy-e2e.sh